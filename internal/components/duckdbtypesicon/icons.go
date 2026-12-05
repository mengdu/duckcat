package duckdbtypesicon

import (
	"github.com/egoist/mygo/ui"
)

func duckdbIcon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	IconTypeArray         = duckdbIcon(`<path d="M4 3H2.75v10H4"/><path d="M12 3h1.25v10H12"/><circle cx="6" cy="8" r="0.75" fill="currentColor" stroke="none"/><circle cx="8" cy="8" r="0.75" fill="currentColor" stroke="none"/><circle cx="10" cy="8" r="0.75" fill="currentColor" stroke="none"/>`)
	IconTypeBlob          = duckdbIcon(`<path d="M5.25 2.5h4.2l2.8 2.8v8.2h-8.5v-11Z"/><path d="M9.25 2.75V5.5H12"/><path d="M5.8 8.1h.8v2.2h-.8M9.3 8.1h.8v2.2h-.8"/>`)
	IconTypeBoolean       = duckdbIcon(`<rect x="2" y="4.25" width="12" height="7.5" rx="3.75"/><circle cx="9.9" cy="8" r="2.15" fill="currentColor" stroke="none"/>`)
	IconTypeDate          = duckdbIcon(`<rect x="2.5" y="3.5" width="11" height="10" rx="1.5"/><path d="M5 2.5v2M11 2.5v2M2.75 6h10.5"/><path d="M5.25 8.25h1.25M8 8.25h1.25M10.75 8.25H12M5.25 10.75H6.5M8 10.75h1.25"/>`)
	IconTypeDecimal       = duckdbIcon(`<path d="M2.5 5.25h2.25v5.5H2.5zM11.25 5.25h2.25v5.5h-2.25z"/><circle cx="8" cy="10.5" r="0.8" fill="currentColor" stroke="none"/>`)
	IconTypeEnum          = duckdbIcon(`<circle cx="3.25" cy="4.5" r="0.65" fill="currentColor" stroke="none"/><circle cx="3.25" cy="8" r="0.65" fill="currentColor" stroke="none"/><circle cx="3.25" cy="11.5" r="0.65" fill="currentColor" stroke="none"/><path d="M5.25 4.5h7.5M5.25 8h5.5M5.25 11.5h6.5"/>`)
	IconTypeFloatingPoint = duckdbIcon(`<path d="M2 9.5c1.25-3 2.4-3 3.65 0s2.4 3 3.65 0 2.4-3 3.7 0"/><circle cx="12.5" cy="4" r="0.8" fill="currentColor" stroke="none"/>`)
	IconTypeGeometry      = duckdbIcon(`<path d="m2.5 12.75 3.2-9.5 3.1 6.2 4.7-3.55-1.3 6.85H2.5Z"/><circle cx="5.7" cy="3.25" r="0.8" fill="currentColor" stroke="none"/><circle cx="8.8" cy="9.45" r="0.8" fill="currentColor" stroke="none"/><circle cx="13.5" cy="5.9" r="0.8" fill="currentColor" stroke="none"/>`)
	IconTypeInteger       = duckdbIcon(`<path d="M5.25 2.5 4.5 13.5M10.75 2.5 10 13.5M2.75 6.1h10.5M2.25 10h10.5"/>`)
	IconTypeInterval      = duckdbIcon(`<path d="M8.18198 9.35355L8.32843 9.20711V9V5.53544C10.0246 5.77806 11.3284 7.23676 11.3284 9C11.3284 10.933 9.76142 12.5 7.82843 12.5C7.04205 12.5 6.31677 12.2411 5.73231 11.8032L8.18198 9.35355Z" fill="currentColor" stroke="currentColor"/><path d="M11.5 4.5L13 3"/><path d="M6.5 1.5H9.5"/><path d="M8 3.5V1.5"/><circle cx="8" cy="9" r="5.5"/>`)
	IconTypeJson          = duckdbIcon(`<path d="M6 2.5H5c-1 0-1.5.5-1.5 1.5v2c0 1-.5 1.5-1.5 2 1 .5 1.5 1 1.5 2v2c0 1 .5 1.5 1.5 1.5h1M10 2.5h1c1 0 1.5.5 1.5 1.5v2c0 1 .5 1.5 1.5 2-1 .5-1.5 1-1.5 2v2c0 1-.5 1.5-1.5 1.5h-1"/><circle cx="8" cy="8" r="0.8" fill="currentColor" stroke="none"/>`)
	IconTypeList          = duckdbIcon(`<path d="M5.5 4h7.5M5.5 8H13M5.5 12H13"/><circle cx="3" cy="4" r="0.65" fill="currentColor" stroke="none"/><circle cx="3" cy="8" r="0.65" fill="currentColor" stroke="none"/><circle cx="3" cy="12" r="0.65" fill="currentColor" stroke="none"/>`)
	IconTypeMap           = duckdbIcon(`<path d="m2.5 4 3.5-1.5L10 4l3.5-1.5v9.5L10 13.5 6 12l-3.5 1.5V4Z"/><path d="M6 2.5V12M10 4v9.5"/>`)
	IconTypeStruct        = duckdbIcon(`<rect x="2" y="2.5" width="4" height="3" rx="0.75"/><rect x="10" y="2.5" width="4" height="3" rx="0.75"/><rect x="6" y="10.5" width="4" height="3" rx="0.75"/><path d="M4 5.5v2h8v-2M8 7.5v3"/>`)
	IconTypeTime          = duckdbIcon(`<circle cx="8" cy="8" r="5.5"/><path d="M8 4.5V8l2.5 1.5"/>`)
	IconTypeTimeTz        = duckdbIcon(`<circle cx="6.75" cy="7" r="4.5"/><path d="M6.75 4.25V7l2 1.25M10 11.25h4M11 13.5l2-4.5"/>`)
	IconTypeTimestamp     = duckdbIcon(`<rect x="2" y="2.5" width="9.5" height="9" rx="1.5"/><path d="M4.5 1.75v2M9 1.75v2M2.25 5h9"/><circle cx="11.25" cy="11.25" r="3"/><path d="M11.25 9.5v1.9l1.2.7"/>`)
	IconTypeTimestampTz   = duckdbIcon(`<rect x="1.75" y="2.25" width="9" height="8.5" rx="1.4"/><path d="M4 1.5v1.8M8.5 1.5v1.8M2 4.75h8.5"/><circle cx="11.25" cy="11.25" r="3"/><path d="M8.25 11.25h6M11.25 8.25c1.4 1.7 1.4 4.3 0 6M11.25 8.25c-1.4 1.7-1.4 4.3 0 6"/>`)
	IconTypeUnion         = duckdbIcon(`<path d="M3 3.5h2.5c1.5 0 2.5 1 2.5 2.5v4c0 1.5 1 2.5 2.5 2.5H13"/><path d="M3 12.5h2.5c1.5 0 2.5-1 2.5-2.5V6c0-1.5 1-2.5 2.5-2.5H13"/>`)
	IconTypeUnknown       = duckdbIcon(`<path d="M5.5 5.5a2.6 2.6 0 0 1 5 1c0 2-2.5 2-2.5 3.75"/><circle cx="8" cy="12.75" r="0.75" fill="currentColor" stroke="none"/>`)
	IconTypeUuid          = duckdbIcon(`<path d="M7.00398 14C7.00398 14 6.70321 12.2092 6.89312 11.041C7.08854 9.83903 7.99994 8 7.99994 8"/><path d="M4.96345 12.9449C4.96345 12.9449 4.66778 11.6773 5.11282 10.1262M9.96714 6.97338C9.16111 5.679 7.43474 5.82193 6.77919 6.50036C6.33033 6.96488 6.09816 7.33855 5.83623 8.17673M9.06827 14C9.06827 14 8.59355 12.0909 9.10562 10.9123C9.54026 9.91193 9.77612 9.81851 9.99996 8.8074"/><path d="M2 7.64647C2 7.64647 2.0092 6.10768 3.053 4.64096M5.67414 2.63411C6.59937 2.26658 7.51686 2.03408 8.40762 2.00346C8.79716 1.99006 9.18158 2.01528 9.55931 2.08468M12.5148 12C12.5148 12 13.6491 10.6116 13.9055 9.318C13.9784 8.95027 13.9825 8.44113 14 8.02466M9.55931 2.08468C9.93839 2.15434 10.3107 2.26851 10.6747 2.43285M9.55931 2.08468L10.6747 2.43285M10.6747 2.43285C11.516 2.81272 12.3127 3.46064 13.045 4.4464C13.3949 4.91755 13.6416 5.40882 13.8083 5.90304"/><path d="M3 11.3654C3 11.3654 3.8917 5.39771 6.44587 4.25545C7.68341 3.702 10.5772 3.9331 11.5464 6.10128C11.9636 6.94811 12.5181 8.64756 11.0084 11.0905C10.3674 12.5852 10.6823 12.7933 10.7922 13.129"/>`)
	IconTypeVarChar       = duckdbIcon(`<path d="M3 3.25h10M8 3.5v9M5.75 12.75h4.5"/><path d="M3 3.25V5M13 3.25V5"/>`)
)
