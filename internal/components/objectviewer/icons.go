package objectviewer

import "github.com/egoist/mygo/ui"

// Pre-parsed SVG icons copied from @lanyue/react-object-viewer.
var (
	IconArrowRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7" viewBox="0 0 7 7"><path transform="translate(1 0)" d="M4.64 2.732l-3-2.5A1 1 0 0 0 0 1v5a1 1 0 0 0 1.64.768l3-2.5a1 1 0 0 0 0-1.536z" fill="currentColor" fill-rule="evenodd" opacity=".675"/></svg>`))
	IconArrowDown  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7" viewBox="0 0 7 7"><path transform="translate(7 1) rotate(90)" d="M4.64 2.732l-3-2.5A1 1 0 0 0 0 1v5a1 1 0 0 0 1.64.768l3-2.5a1 1 0 0 0 0-1.536z" fill="currentColor" fill-rule="evenodd" opacity=".675"/></svg>`))
	IconEllipsis   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 448 512" fill="currentColor"><path d="M8 256a56 56 0 1 1 112 0A56 56 0 1 1 8 256zm160 0a56 56 0 1 1 112 0 56 56 0 1 1 -112 0zm216-56a56 56 0 1 1 0 112 56 56 0 1 1 0-112z"/></svg>`))

	IconObject = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 16 16"><path d="M16 12a4 4 0 0 1-4 4H4a4 4 0 0 1-4-4V4a4 4 0 0 1 4-4h8a4 4 0 0 1 4 4" fill="#7e91ff"/><path d="M13.1 7.31l-1.15-.5V5.3A2.21 2.21 0 0 0 9.6 3.15a.75.75 0 0 0 0 1.5c.26 0 .86.08.86.65v2a.75.75 0 0 0 .44.7.75.75 0 0 0-.45.69v2c0 .3-.17.66-.85.66a.75.75 0 1 0 0 1.5 2.18 2.18 0 0 0 2.35-2.15V9.19l1.15-.5a.75.75 0 0 0 0-1.37zM5.55 7.3v-2c0-.57.6-.65.86-.65a.75.75 0 0 0 0-1.5A2.21 2.21 0 0 0 4.05 5.3v1.51l-1.15.5a.75.75 0 0 0 0 1.38l1.15.5v1.51a2.18 2.18 0 0 0 2.35 2.15.75.75 0 0 0 0-1.5c-.68 0-.84-.36-.85-.65v-2A.75.75 0 0 0 5.1 8a.75.75 0 0 0 .45-.7z" fill="#ffffff"/></svg>`))
	IconArray  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 16 16"><path d="M12 16H4a4 4 0 0 1-4-4V4a4 4 0 0 1 4-4h8a4 4 0 0 1 4 4v8a4 4 0 0 1-4 4z" fill="#ff9800"/><path d="M6.7 12.65h-2a.75.75 0 0 1-.75-.75v-7a.75.75 0 0 1 .75-.75h2a.75.75 0 0 1 0 1.5H5.45v5.5H6.7a.75.75 0 1 1 0 1.5zM11.7 12.65h-2a.75.75 0 0 1 0-1.5h1.25v-5.5H9.7a.75.75 0 0 1 0-1.5h2a.75.75 0 0 1 .75.75v7a.75.75 0 0 1-.75.75z" fill="#ffffff"/></svg>`))
	IconString = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 16 16"><path d="M16 12a4 4 0 0 1-4 4H4a4 4 0 0 1-4-4V4a4 4 0 0 1 4-4h8a4 4 0 0 1 4 4" fill="#33b277"/><path d="M6.4 5.65h.2a.75.75 0 0 0 0-1.5h-.2A2.55 2.55 0 0 0 3.85 6.7v4.2a.75.75 0 0 0 .75.75.74.74 0 0 0 .25-.05v.05H6.1a1.2 1.2 0 0 0 1.25-1.25A1.2 1.2 0 0 0 6.1 9.15h-.75V6.7A1 1 0 0 1 6.4 5.65zM11.1 9.15h-.75V6.3a.61.61 0 0 1 .65-.65h.6a.75.75 0 0 0 0-1.5H11A2.13 2.13 0 0 0 8.85 6.3v4.6a.75.75 0 0 0 .75.75.74.74 0 0 0 .25-.05v.05h1.25a1.2 1.2 0 0 0 1.25-1.25 1.2 1.2 0 0 0-1.25-1.25z" fill="#ffffff"/></svg>`))
	IconNumber = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 16 16"><path d="M12 16H4a4 4 0 0 1-4-4V4a4 4 0 0 1 4-4h8a4 4 0 0 1 4 4v8a4 4 0 0 1-4 4z" fill="#2196f3"/><path d="M12 6h-1l.26-1a.75.75 0 1 0-1.45-.38L9.41 6H7.87l.26-1a.75.75 0 1 0-1.45-.37L6.32 6H5a.75.75 0 0 0 0 1.5h.9l-.42 1.75H4a.75.75 0 0 0 0 1.5h1.1l-.22.86a.75.75 0 0 0 .54.91h.19a.75.75 0 0 0 .72-.52l.32-1.24h1.52l-.2.76a.75.75 0 0 0 .54.92h.19a.75.75 0 0 0 .72-.56l.3-1.14H11a.75.75 0 0 0 0-1.5h-.89l.46-1.75H12A.75.75 0 0 0 12 6zM8.56 9.25H7l.48-1.75H9z" fill="#ffffff"/></svg>`))
	IconBool   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 16 16"><path d="M12 16H4a4 4 0 0 1-4-4V4a4 4 0 0 1 4-4h8a4 4 0 0 1 4 4v8a4 4 0 0 1-4 4z" fill="#dd6547"/><path d="M7.53 4.28h-4a.75.75 0 0 0 0 1.5h1.24v5.25a.75.75 0 0 0 .75.75.75.75 0 0 0 .72-.78V5.75h1.29a.75.75 0 0 0 0-1.5zM12.51 7.32h-2.25V5.8h2.25a.75.75 0 0 0 0-1.5h-3a.75.75 0 0 0-.73.7v6a.75.75 0 0 0 .75.75.75.75 0 0 0 .75-.75V8.8h2.25a.75.75 0 0 0 0-1.5z" fill="#ffffff"/></svg>`))
	IconNull   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 16 16"><path d="M16 12.3a3.76 3.76 0 0 1-3.7 3.7H3.7A3.69 3.69 0 0 1 0 12.3V3.7A3.69 3.69 0 0 1 3.7 0h8.6A3.69 3.69 0 0 1 16 3.7z" fill="#978998"/><path d="M10.68 4.73l.48-.86a.75.75 0 1 0-1.31-.73L9.37 4A4.2 4.2 0 0 0 8 3.75a4.23 4.23 0 0 0-2.68 7.52l-.48.86a.75.75 0 1 0 1.31.73l.48-.86a4.2 4.2 0 0 0 1.37.25 4.23 4.23 0 0 0 2.68-7.52zM5.25 8a2.73 2.73 0 0 1 3.38-2.67L6.06 9.95A2.74 2.74 0 0 1 5.25 8zM8 10.75a2.73 2.73 0 0 1-.63-.08l2.57-4.62A2.75 2.75 0 0 1 8 10.75z" fill="#ffffff"/></svg>`))
)

// KindIcon returns the colored type badge SVG for the given Kind.
func KindIcon(k Kind) *ui.SVG {
	switch k {
	case KindObject:
		return IconObject
	case KindArray:
		return IconArray
	case KindString:
		return IconString
	case KindNumber:
		return IconNumber
	case KindBool:
		return IconBool
	default:
		return IconNull
	}
}
