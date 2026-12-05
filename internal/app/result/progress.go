package result

import (
	"duckcat/internal/db"
	"slices"
)

func progressRatio(value, maximum float64) float64 {
	if maximum <= 0 {
		return 0
	}
	return min(max(value/maximum, 0), 1)
}

func computeProgressMax(result *db.QueryResult, rules []columnRender) map[int]float64 {
	maxima := make(map[int]float64)
	if result == nil {
		return maxima
	}
	for col, rule := range rules {
		if !rule.AutoMax {
			continue
		}
		maximum := float64(0)
		for _, row := range result.Data {
			if col >= len(row) {
				continue
			}
			if number, ok := renderNumber(row[col], result.Fields[col].Type); ok {
				maximum = max(maximum, number)
			}
		}
		maxima[col] = maximum
	}
	return maxima
}

// Scale over the returned data, independently of sorting or the viewport.
// Large results are scanned off the UI thread and published only to the
// result that requested the scan.
func (a *Module) syncProgressMax(tab *Document) {
	state := tab.State
	if state.progressMaxReady || state.progressMaxLoading {
		return
	}
	autoCount := 0
	for _, rule := range state.renderers {
		if rule.AutoMax {
			autoCount++
		}
	}
	apply := func(maxima map[int]float64) {
		for col, maximum := range maxima {
			state.renderers[col].Max = maximum
		}
		state.progressMaxReady, state.progressMaxLoading = true, false
	}
	if autoCount == 0 || state.QueryResult == nil {
		apply(nil)
		return
	}
	result := state.QueryResult
	if len(result.Data)*autoCount <= resultFindAsyncThreshold || (a.MainWindow == nil && a.DispatchOverride == nil) {
		apply(computeProgressMax(result, state.renderers))
		return
	}
	state.progressMaxLoading = true
	rules := slices.Clone(state.renderers)
	sequence, id, window := state.Sequence, tab.ID, a.MainWindow
	go func() {
		maxima := computeProgressMax(result, rules)
		a.DispatchFor(window, func() {
			if state.Sequence != sequence || state.QueryResult != result {
				return
			}
			if a.FindDocument != nil {
				current := a.FindDocument(id)
				if current == nil || current.State != state {
					return
				}
			}
			apply(maxima)
			a.Invalidate()
		})
	}()
}
