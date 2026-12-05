package datagrid

import "github.com/egoist/mygo/ui"

// SelectionRange describes a normalized rectangular selection in cell coordinates (inclusive).
type SelectionRange struct {
	TX, TY int
	BX, BY int
}

// CellCoord identifies a single cell by column and row index.
type CellCoord struct {
	Col, Row int
}

// MatchKind identifies which grid region a search match belongs to.
type MatchKind uint8

const (
	MatchNone MatchKind = iota
	MatchHeader
	MatchRowNumber
	MatchCell
)

// MatchTarget identifies a specific matched header, row number, or cell in display coordinates.
type MatchTarget struct {
	Kind MatchKind
	Row  int
	Col  int
}

// SortDirection represents the 3-state sort cycle (none -> desc -> asc -> none).
type SortDirection uint8

const (
	SortNone SortDirection = iota
	SortDesc
	SortAsc
)

// SortState identifies the active sorted column and direction.
type SortState struct {
	Col int
	Dir SortDirection
}

// ColumnDef describes a single column in the DataGrid.
type ColumnDef struct {
	Name         string
	Type         string
	DefaultWidth float32
	Icon         *ui.SVG
	Align        ui.Align
}

// Palette defines the grid colors matching the Light/Dark styles of @lanyue/react-data-grid.
type Palette struct {
	Border             ui.Color
	CellBg             ui.Color
	HeaderBg           ui.Color
	Nth6n3Bg           ui.Color
	Nth6n6Bg           ui.Color
	SelectionBg        ui.Color
	HeaderSelectionBg  ui.Color
	SelectionBorder    ui.Color
	AnchorBorder       ui.Color
	FullSelectedBg     ui.Color
	FullSelectedText   ui.Color
	ResizeIndicator    ui.Color
	Shadow             ui.Color
	MatchBg            ui.Color
	CurrentMatchBg     ui.Color
	CurrentMatchBorder ui.Color
}

// DefaultPalette returns the Light or Dark DataGrid palette for theme t.
func DefaultPalette(t *ui.Theme) Palette {
	if t != nil && t.Dark {
		return Palette{
			Border:             ui.Hex("#363a44"),
			CellBg:             ui.Hex("#20232b"),
			HeaderBg:           ui.Hex("#292d36"),
			Nth6n3Bg:           ui.Hex("#242832"),
			Nth6n6Bg:           ui.Hex("#22262f"),
			SelectionBg:        ui.RGBA(26, 66, 232, 0.16),
			HeaderSelectionBg:  ui.RGBA(26, 66, 232, 0.22),
			SelectionBorder:    ui.Hex("#3b5bdb"),
			AnchorBorder:       ui.Hex("#4c6ef5"),
			FullSelectedBg:     ui.Hex("#1A42E8"),
			FullSelectedText:   ui.Hex("#e2f0ff"),
			ResizeIndicator:    ui.RGBA(180, 188, 204, 0.45),
			Shadow:             ui.RGBA(0, 0, 0, 0.24),
			MatchBg:            ui.RGBA(232, 184, 109, 0.22),
			CurrentMatchBg:     ui.RGBA(232, 184, 109, 0.52),
			CurrentMatchBorder: ui.RGBA(245, 204, 122, 0.95),
		}
	}
	return Palette{
		Border:             ui.Hex("#e5e7eb"),
		CellBg:             ui.Hex("#ffffff"),
		HeaderBg:           ui.Hex("#f6f9fc"),
		Nth6n3Bg:           ui.Hex("#f5faff"),
		Nth6n6Bg:           ui.Hex("#f8f9f9"),
		SelectionBg:        ui.RGBA(26, 66, 232, 0.12),
		HeaderSelectionBg:  ui.RGBA(26, 66, 232, 0.20),
		SelectionBorder:    ui.Hex("#1A42E8"),
		AnchorBorder:       ui.Hex("#1A42E8"),
		FullSelectedBg:     ui.Hex("#1A42E8"),
		FullSelectedText:   ui.Hex("#e2f0ff"),
		ResizeIndicator:    ui.RGBA(158, 158, 158, 0.45),
		Shadow:             ui.RGBA(0, 0, 0, 0.08),
		MatchBg:            ui.RGBA(230, 160, 40, 0.24),
		CurrentMatchBg:     ui.RGBA(240, 165, 24, 0.50),
		CurrentMatchBorder: ui.RGBA(196, 118, 12, 0.95),
	}
}

// Config configures DataGrid rendering and callbacks for a frame.
type Config struct {
	RowCount         int
	Columns          []ColumnDef
	BorderWidth      float32
	HeaderHeight     float32
	DefaultRowHeight float32
	ColumnResize     bool
	RowResize        bool
	Sort             SortState
	Palette          *Palette

	RenderCell        func(c *ui.Context, row, col int)
	CellBackground    func(row, col int) (ui.Color, bool)
	MatchAt           func(kind MatchKind, row, col int) (matched, current bool)
	OnSort            func(col int)
	OnCellDoubleClick func(row, col int)
	OnCellClick       func(row, col int)
	OnCopy            func()
	OnFind            func()
	OnEscape          func() bool
	OnCellMenu        func(m *ui.Menu, row, col int)
	OnHeaderMenu      func(m *ui.Menu, col int)
	OnSelectionChange func(sel *SelectionRange)
}
