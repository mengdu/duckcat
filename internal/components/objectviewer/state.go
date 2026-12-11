package objectviewer

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

const defaultBatchItems = 50

// RowKind distinguishes regular object nodes from Load More rows.
type RowKind uint8

const (
	RowNode RowKind = iota
	RowLoadMore
)

// FlatRow represents a single virtualized row in the flattened tree.
type FlatRow struct {
	Kind      RowKind
	RootIndex int
	Node      *Node
	Depth     int
	Expanded  bool
	Remaining int
	ShowNext  int

	// ancestorLines tracks branches continuing past this subtree, excluding
	// the immediate parent. lastChild ends the parent's branch at this row.
	ancestorLines []bool
	lastChild     bool
}

// RowKey provides a stable, comparable item key for ui.List.
type RowKey struct {
	Root int
	Path string
	More bool
}

type rootState struct {
	root      *Node
	expanded  map[string]bool
	showLimit map[string]int
	flat      []FlatRow
}

// State manages virtualized flattening, lazy root materialization, expansion,
// and pagination state for an ObjectViewer instance.
type State struct {
	List ui.ListState

	count            int
	expandLevel      int
	defaultShowItems int
	totalRows        int
	roots            map[int]*rootState
	orderedRoots     []int
	previewCache     map[int]*Node
	initialized      bool
}

func normalizeShowItems(n int) int {
	if n <= 0 {
		return defaultBatchItems
	}
	return n
}

// Reset clears expansion and scroll state for a new dataset.
func (s *State) Reset(count, expandLevel, defaultShowItems int) {
	s.List = ui.ListState{}
	s.count = max(0, count)
	s.expandLevel = max(0, expandLevel)
	s.defaultShowItems = normalizeShowItems(defaultShowItems)
	s.totalRows = s.count
	s.roots = nil
	s.orderedRoots = nil
	s.previewCache = nil
	s.initialized = false
}

func (s *State) sync(cfg Config) {
	count := max(0, cfg.Count)
	expandLevel := max(0, cfg.ExpandLevel)
	showItems := normalizeShowItems(cfg.DefaultShowItems)

	if s.count != count || s.expandLevel != expandLevel || s.defaultShowItems != showItems {
		s.Reset(count, expandLevel, showItems)
	}

	if !s.initialized {
		s.initialized = true
		if expandLevel > 0 && cfg.Root != nil && count > 0 {
			maxInit := min(count, 64)
			for i := 0; i < maxInit; i++ {
				s.ensureRootState(i, cfg)
			}
			s.recomputeLayout()
		}
	}
}

// TotalRows returns the current flattened row count across all roots.
func (s *State) TotalRows() int {
	return s.totalRows
}

// FlatIndexOfRoot returns the flattened virtual row index of rootIdx, or -1 if out of range.
func (s *State) FlatIndexOfRoot(rootIdx int) int {
	if rootIdx < 0 || rootIdx >= s.count {
		return -1
	}
	cursorFlat := 0
	cursorRoot := 0
	for _, rIdx := range s.orderedRoots {
		if rootIdx < rIdx {
			return cursorFlat + (rootIdx - cursorRoot)
		}
		cursorFlat += rIdx - cursorRoot
		if rootIdx == rIdx {
			return cursorFlat
		}
		cursorFlat += len(s.roots[rIdx].flat)
		cursorRoot = rIdx + 1
	}
	return cursorFlat + (rootIdx - cursorRoot)
}

// RowKeyAt returns the stable RowKey at flatIdx without materializing collapsed roots.
func (s *State) RowKeyAt(flatIdx int) any {
	if flatIdx < 0 || flatIdx >= s.totalRows {
		return RowKey{Root: flatIdx}
	}
	cursorFlat := 0
	cursorRoot := 0
	for _, rIdx := range s.orderedRoots {
		gap := rIdx - cursorRoot
		if flatIdx < cursorFlat+gap {
			return RowKey{Root: cursorRoot + (flatIdx - cursorFlat)}
		}
		cursorFlat += gap
		rs := s.roots[rIdx]
		span := len(rs.flat)
		if flatIdx < cursorFlat+span {
			fr := rs.flat[flatIdx-cursorFlat]
			if fr.Kind == RowLoadMore {
				return RowKey{Root: rIdx, Path: fr.Node.Path, More: true}
			}
			return RowKey{Root: rIdx, Path: fr.Node.Path}
		}
		cursorFlat += span
		cursorRoot = rIdx + 1
	}
	return RowKey{Root: cursorRoot + (flatIdx - cursorFlat)}
}

// RowAt resolves the FlatRow for flatIdx, lazily building collapsed root previews as needed.
func (s *State) RowAt(flatIdx int, cfg Config) FlatRow {
	if flatIdx < 0 || flatIdx >= s.totalRows {
		return FlatRow{}
	}
	cursorFlat := 0
	cursorRoot := 0
	for _, rIdx := range s.orderedRoots {
		gap := rIdx - cursorRoot
		if flatIdx < cursorFlat+gap {
			return s.collapsedRootRow(cursorRoot+(flatIdx-cursorFlat), cfg)
		}
		cursorFlat += gap
		rs := s.roots[rIdx]
		span := len(rs.flat)
		if flatIdx < cursorFlat+span {
			return rs.flat[flatIdx-cursorFlat]
		}
		cursorFlat += span
		cursorRoot = rIdx + 1
	}
	return s.collapsedRootRow(cursorRoot+(flatIdx-cursorFlat), cfg)
}

func (s *State) collapsedRootRow(rootIdx int, cfg Config) FlatRow {
	if rs, ok := s.roots[rootIdx]; ok && len(rs.flat) > 0 {
		return rs.flat[0]
	}
	if s.previewCache == nil {
		s.previewCache = make(map[int]*Node)
	}
	node, ok := s.previewCache[rootIdx]
	if !ok {
		if len(s.previewCache) >= 256 {
			s.previewCache = make(map[int]*Node)
		}
		var name string
		var val any
		if cfg.Root != nil && rootIdx >= 0 && rootIdx < s.count {
			name, val = cfg.Root(rootIdx)
		}
		node = BuildRoot(name, val)
		s.previewCache[rootIdx] = node
	}
	return FlatRow{
		Kind:      RowNode,
		RootIndex: rootIdx,
		Node:      node,
		Depth:     0,
		Expanded:  false,
	}
}

// Toggle expands or collapses the node at (rootIdx, path).
func (s *State) Toggle(rootIdx int, path string, cfg Config) {
	if rootIdx < 0 || rootIdx >= s.count {
		return
	}
	rs := s.ensureRootState(rootIdx, cfg)
	if rs.expanded[path] {
		delete(rs.expanded, path)
	} else {
		rs.expanded[path] = true
	}
	rs.rebuildFlat(rootIdx, normalizeShowItems(cfg.DefaultShowItems))
	s.recomputeLayout()
}

// LoadMore expands the visible child limit for (rootIdx, parentPath).
func (s *State) LoadMore(rootIdx int, parentPath string, cfg Config) {
	if rootIdx < 0 || rootIdx >= s.count {
		return
	}
	showItems := normalizeShowItems(cfg.DefaultShowItems)
	rs := s.ensureRootState(rootIdx, cfg)
	cur := rs.showLimit[parentPath]
	if cur <= 0 {
		cur = showItems
	}
	rs.showLimit[parentPath] = cur + showItems
	if cfg.ExpandLevel > 0 {
		if target := findNodeByPath(rs.root, parentPath); target != nil {
			children := target.EnsureChildrenLimit(rs.showLimit[parentPath])
			end := min(len(children), rs.showLimit[parentPath])
			for i := cur; i < end; i++ {
				expandToLevel(children[i], cfg.ExpandLevel, showItems, rs.expanded)
			}
		}
	}
	rs.rebuildFlat(rootIdx, showItems)
	s.recomputeLayout()
}

func (s *State) ensureRootState(rootIdx int, cfg Config) *rootState {
	if s.roots == nil {
		s.roots = make(map[int]*rootState)
	}
	if rs, ok := s.roots[rootIdx]; ok {
		return rs
	}

	var rootNode *Node
	if s.previewCache != nil {
		if cached, ok := s.previewCache[rootIdx]; ok {
			rootNode = cached
			delete(s.previewCache, rootIdx)
		}
	}
	if rootNode == nil {
		var name string
		var val any
		if cfg.Root != nil && rootIdx >= 0 && rootIdx < s.count {
			name, val = cfg.Root(rootIdx)
		}
		rootNode = BuildRoot(name, val)
	}

	showItems := normalizeShowItems(cfg.DefaultShowItems)
	rs := &rootState{
		root:      rootNode,
		expanded:  make(map[string]bool),
		showLimit: make(map[string]int),
	}
	if cfg.ExpandLevel > 0 {
		expandToLevel(rootNode, cfg.ExpandLevel, showItems, rs.expanded)
	}
	rs.rebuildFlat(rootIdx, showItems)
	s.roots[rootIdx] = rs
	return rs
}

func (s *State) recomputeLayout() {
	ordered := s.orderedRoots[:0]
	total := s.count
	for rIdx, rs := range s.roots {
		if len(rs.flat) > 1 {
			ordered = append(ordered, rIdx)
			total += len(rs.flat) - 1
		}
	}
	slices.Sort(ordered)
	s.orderedRoots = ordered
	s.totalRows = total
}

func expandToLevel(node *Node, maxDepth, limit int, expanded map[string]bool) {
	if node == nil || !node.Expandable() || node.Depth >= maxDepth {
		return
	}
	expanded[node.Path] = true
	children := node.EnsureChildrenLimit(limit)
	n := min(len(children), limit)
	for i := 0; i < n; i++ {
		expandToLevel(children[i], maxDepth, limit, expanded)
	}
}

func findNodeByPath(node *Node, path string) *Node {
	if node == nil || node.Path == path {
		return node
	}
	if len(node.children) == 0 {
		return nil
	}
	for _, ch := range node.children {
		if found := findNodeByPath(ch, path); found != nil {
			return found
		}
	}
	return nil
}

func (rs *rootState) rebuildFlat(rootIdx, defaultShowItems int) {
	rs.flat = rs.flat[:0]
	rs.appendNode(rootIdx, rs.root, defaultShowItems, nil, true)
}

func (rs *rootState) appendNode(rootIdx int, node *Node, defaultShowItems int, ancestorLines []bool, lastChild bool) {
	expanded := node.Expandable() && rs.expanded[node.Path]
	rs.flat = append(rs.flat, FlatRow{
		Kind:          RowNode,
		RootIndex:     rootIdx,
		Node:          node,
		Depth:         node.Depth,
		Expanded:      expanded,
		ancestorLines: ancestorLines,
		lastChild:     lastChild,
	})
	if !expanded {
		return
	}

	limit := rs.showLimit[node.Path]
	if limit <= 0 {
		limit = defaultShowItems
	}
	shown := min(node.ChildLen, limit)
	children := node.EnsureChildrenLimit(shown)
	shown = min(len(children), shown)
	childLines := ancestorLines
	if node.Depth > 0 {
		childLines = append(slices.Clone(ancestorLines), !lastChild)
	}
	for i := 0; i < shown; i++ {
		rs.appendNode(rootIdx, children[i], defaultShowItems, childLines, i == node.ChildLen-1)
	}
	if shown < node.ChildLen {
		remaining := node.ChildLen - shown
		rs.flat = append(rs.flat, FlatRow{
			Kind:          RowLoadMore,
			RootIndex:     rootIdx,
			Node:          node,
			Depth:         node.Depth + 1,
			Remaining:     remaining,
			ShowNext:      min(remaining, defaultShowItems),
			ancestorLines: childLines,
			lastChild:     true,
		})
	}
}
