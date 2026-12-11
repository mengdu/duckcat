package objectviewer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Kind identifies the JSON/object value kind of a Node.
type Kind uint8

const (
	KindNull Kind = iota
	KindBool
	KindNumber
	KindString
	KindArray
	KindObject
)

// Entry represents one key/value field inside an OrderedObject.
type Entry struct {
	Key   string
	Value any
}

// OrderedObject preserves exact key insertion order when rendering and marshaling.
type OrderedObject struct {
	Entries []Entry
}

// LazyArray provides indexed access to array items without eager copying.
type LazyArray interface {
	ArrayLen() int
	ArrayItem(index int) any
}

// LazyObject provides indexed access to ordered key/value entries without eager copying.
type LazyObject interface {
	ObjectLen() int
	ObjectEntry(index int) Entry
}

// MarshalJSON writes the object keys in exact slice order without HTML escaping.
func (o OrderedObject) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, entry := range o.Entries {
		if i > 0 {
			buf.WriteByte(',')
		}
		keyBytes, err := MarshalValueJSON(entry.Key)
		if err != nil {
			return nil, err
		}
		valBytes, err := MarshalValueJSON(entry.Value)
		if err != nil {
			return nil, err
		}
		buf.Write(keyBytes)
		buf.WriteByte(':')
		buf.Write(valBytes)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// MarshalValueJSON marshals v as compact JSON without escaping '<', '>', or '&'.
func MarshalValueJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// ParseJSON decodes raw JSON while preserving object key order (via OrderedObject)
// and exact number formatting (via json.Number).
func ParseJSON(raw string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()

	val, err := decodeJSONValue(dec)
	if err != nil {
		return nil, err
	}

	// Ensure there are no trailing tokens after the root JSON value.
	if tok, err := dec.Token(); err != io.EOF {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("unexpected trailing JSON token %v", tok)
	}
	return val, nil
}

func decodeJSONValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	return decodeJSONToken(dec, tok)
}

func decodeJSONToken(dec *json.Decoder, tok json.Token) (any, error) {
	delim, isDelim := tok.(json.Delim)
	if !isDelim {
		return tok, nil
	}

	switch delim {
	case '{':
		var obj OrderedObject
		for dec.More() {
			kTok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key, ok := kTok.(string)
			if !ok {
				return nil, fmt.Errorf("expected JSON object key, got %T", kTok)
			}
			val, err := decodeJSONValue(dec)
			if err != nil {
				return nil, err
			}
			obj.Entries = append(obj.Entries, Entry{Key: key, Value: val})
		}
		endTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		if endTok != json.Delim('}') {
			return nil, errors.New("expected closing '}'")
		}
		return obj, nil

	case '[':
		items := make([]any, 0)
		for dec.More() {
			val, err := decodeJSONValue(dec)
			if err != nil {
				return nil, err
			}
			items = append(items, val)
		}
		endTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		if endTok != json.Delim(']') {
			return nil, errors.New("expected closing ']'")
		}
		return items, nil

	default:
		return nil, fmt.Errorf("unexpected JSON delimiter %q", delim)
	}
}

// Node represents a single element in the object tree.
type Node struct {
	Key      string
	Name     string
	Kind     Kind
	Value    any
	Depth    int
	Path     string
	ChildLen int

	children []*Node
	built    bool
}

// BuildRoot constructs the root Node for a value with optional display name.
func BuildRoot(name string, val any) *Node {
	return buildNode("", name, val, 0, "")
}

func buildNode(key, name string, val any, depth int, path string) *Node {
	n := &Node{
		Key:   key,
		Name:  name,
		Value: val,
		Depth: depth,
		Path:  path,
	}

	switch v := val.(type) {
	case nil:
		n.Kind = KindNull
	case bool:
		n.Kind = KindBool
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, json.Number:
		n.Kind = KindNumber
	case string:
		n.Kind = KindString
	case []any:
		n.Kind = KindArray
		n.ChildLen = len(v)
	case LazyArray:
		n.Kind = KindArray
		n.ChildLen = v.ArrayLen()
	case OrderedObject:
		n.Kind = KindObject
		n.ChildLen = len(v.Entries)
	case *OrderedObject:
		if v == nil {
			n.Kind = KindNull
			n.Value = nil
		} else {
			n.Kind = KindObject
			n.Value = *v
			n.ChildLen = len(v.Entries)
		}
	case LazyObject:
		n.Kind = KindObject
		n.ChildLen = v.ObjectLen()
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		entries := make([]Entry, len(keys))
		for i, k := range keys {
			entries[i] = Entry{Key: k, Value: v[k]}
		}
		obj := OrderedObject{Entries: entries}
		n.Kind = KindObject
		n.Value = obj
		n.ChildLen = len(entries)
	default:
		n.Kind = KindString
		n.Value = fmt.Sprint(v)
	}

	return n
}

// Expandable reports whether the node has nested children that can be expanded.
func (n *Node) Expandable() bool {
	return (n.Kind == KindObject || n.Kind == KindArray) && n.ChildLen > 0
}

// EnsureChildren lazily builds and returns all child nodes.
func (n *Node) EnsureChildren() []*Node {
	if n == nil {
		return nil
	}
	return n.EnsureChildrenLimit(n.ChildLen)
}

// EnsureChildrenLimit incrementally builds and returns up to limit child nodes.
func (n *Node) EnsureChildrenLimit(limit int) []*Node {
	if n == nil || !n.Expandable() {
		if n != nil {
			n.built = true
		}
		return nil
	}
	target := min(max(limit, 0), n.ChildLen)
	if len(n.children) >= target {
		if len(n.children) >= n.ChildLen {
			n.built = true
		}
		return n.children
	}

	start := len(n.children)
	if cap(n.children) < target {
		grown := make([]*Node, start, target)
		copy(grown, n.children)
		n.children = grown
	}

	switch v := n.Value.(type) {
	case OrderedObject:
		for i := start; i < target; i++ {
			entry := v.Entries[i]
			childPath := joinChildPath(n.Path, "k", i, entry.Key)
			n.children = append(n.children, buildNode(entry.Key, "", entry.Value, n.Depth+1, childPath))
		}
	case LazyObject:
		for i := start; i < target; i++ {
			entry := v.ObjectEntry(i)
			childPath := joinChildPath(n.Path, "k", i, entry.Key)
			n.children = append(n.children, buildNode(entry.Key, "", entry.Value, n.Depth+1, childPath))
		}
	case []any:
		for i := start; i < target; i++ {
			idxKey := strconv.Itoa(i)
			childPath := joinChildPath(n.Path, "i", i, idxKey)
			n.children = append(n.children, buildNode(idxKey, "", v[i], n.Depth+1, childPath))
		}
	case LazyArray:
		for i := start; i < target; i++ {
			idxKey := strconv.Itoa(i)
			childPath := joinChildPath(n.Path, "i", i, idxKey)
			n.children = append(n.children, buildNode(idxKey, "", v.ArrayItem(i), n.Depth+1, childPath))
		}
	}
	n.built = len(n.children) >= n.ChildLen
	return n.children
}

func joinChildPath(parent, tag string, idx int, key string) string {
	seg := tag + ":" + strconv.Itoa(idx) + ":" + key
	if parent == "" {
		return seg
	}
	return parent + "/" + seg
}

// CopyText returns the clipboard representation of the node's value.
func (n *Node) CopyText() string {
	if n == nil {
		return "null"
	}
	switch n.Kind {
	case KindNull:
		return "null"
	case KindString:
		if s, ok := n.Value.(string); ok {
			return s
		}
		return fmt.Sprint(n.Value)
	case KindBool:
		if b, ok := n.Value.(bool); ok {
			return strconv.FormatBool(b)
		}
		return fmt.Sprint(n.Value)
	case KindNumber:
		return formatNumberLiteral(n.Value)
	case KindObject, KindArray:
		b, err := MarshalValueJSON(n.Value)
		if err == nil {
			return string(b)
		}
		return fmt.Sprint(n.Value)
	default:
		return fmt.Sprint(n.Value)
	}
}

// TooltipText returns a full readable preview for long leaf strings, or empty if short.
func (n *Node) TooltipText() string {
	if n == nil || n.Kind != KindString {
		return ""
	}
	s, ok := n.Value.(string)
	if !ok {
		return ""
	}
	const shortThreshold = 80
	const maxTooltipRunes = 500
	hasNewline := false
	runes := 0
	cutByte := -1
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == '\r' || r == '\n' {
			hasNewline = true
		}
		if runes == maxTooltipRunes {
			cutByte = i
			break
		}
		runes++
		i += size
	}
	if cutByte >= 0 {
		return s[:cutByte] + "…"
	}
	if runes <= shortThreshold && !hasNewline {
		return ""
	}
	return s
}

func formatNumberLiteral(v any) string {
	switch n := v.(type) {
	case json.Number:
		return n.String()
	case int:
		return strconv.Itoa(n)
	case int8:
		return strconv.FormatInt(int64(n), 10)
	case int16:
		return strconv.FormatInt(int64(n), 10)
	case int32:
		return strconv.FormatInt(int64(n), 10)
	case int64:
		return strconv.FormatInt(n, 10)
	case uint:
		return strconv.FormatUint(uint64(n), 10)
	case uint8:
		return strconv.FormatUint(uint64(n), 10)
	case uint16:
		return strconv.FormatUint(uint64(n), 10)
	case uint32:
		return strconv.FormatUint(uint64(n), 10)
	case uint64:
		return strconv.FormatUint(n, 10)
	case float32:
		return strconv.FormatFloat(float64(n), 'g', -1, 32)
	case float64:
		return strconv.FormatFloat(n, 'g', -1, 64)
	default:
		return fmt.Sprint(v)
	}
}

func compactInlineString(s string) string {
	return escapeCompactQuotedString(s, 120)
}

func escapeCompactQuotedString(s string, maxRunes int) string {
	var b strings.Builder
	b.Grow(min(len(s)+2, maxRunes+8))
	b.WriteByte('"')
	count := 0
	truncated := false
	for i := 0; i < len(s); {
		if count >= maxRunes {
			truncated = true
			break
		}
		if s[i] == '\r' {
			b.WriteString(`\r`)
			count += 2
			i++
			if i < len(s) && s[i] == '\n' && count < maxRunes {
				b.WriteString(`\n`)
				count += 2
				i++
			}
			continue
		}
		switch s[i] {
		case '\n':
			b.WriteString(`\n`)
			count += 2
			i++
		case '\t':
			b.WriteString(`\t`)
			count += 2
			i++
		case '"':
			b.WriteString(`\"`)
			count += 2
			i++
		default:
			r, size := utf8.DecodeRuneInString(s[i:])
			b.WriteRune(r)
			count++
			i += size
		}
	}
	if truncated {
		b.WriteString("…")
	}
	b.WriteByte('"')
	return b.String()
}
