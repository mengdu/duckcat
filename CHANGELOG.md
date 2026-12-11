# Changelog

All notable changes to Duckcat will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.0] - 2026-12-11

### Added

- Dedicated run-selection icon and tooltip when SQL text is selected in the editor.

### Changed

- Improve result grid responsiveness for large text and nested values with bounded cell and tooltip previews and cached display values.
- Load object viewer children and cell inspector JSON formatting on demand, and display long text values in a read-only editor.
- Run result searches asynchronously for complex values and large strings, and avoid prefilling the search field with oversized cell values.
- Refine object viewer indentation guides, leaf markers, compact icons, and load-more controls.

### Fixed

- Preserve the result grid scroll position when selecting rows and columns.
- Truncate long column types in the status bar and cell inspector footer, and limit type tooltip previews to keep the layout compact.

## [0.3.0] - 2026-12-09

### Added

- Result column picker with visibility toggles, fuzzy search, drag-and-drop reordering, and controls to show all columns or reset their order.
- XLSX export with styled headers, column widths adapted to content, native date and time values, and automatic splitting into multiple sheets for large results.
- Export history popover in the footer with progress indicators, unread status, SQL previews, and actions to open exported files or reveal them in their folder. History and the last export directory are persisted.
- Selection export to CSV or TSV with column headers.
- SQL completion for schemas, tables, views, and columns across all attached databases, loaded independently of sidebar expansion. Matching names are suggested as you type, with source information, field types, SVG kind icons, and highlighted matching characters.
- Footer loading indicator for completion metadata requests lasting longer than 150 ms.
- Per-query keyword case toggle beside the Stop button, defaulting to lowercase and persisted with saved queries and workspace sessions.
- Editor shortcuts for toggling soft wrap (`Option+Z` / `Alt+Z`) and adding cursors to selected line ends (`Shift+Option+I` / `Alt+Shift+I`).

### Changed

- Display Query Logs in a larger, responsive frosted-glass popover anchored to its trigger.
- Apply visible-column selection and custom column order consistently to result copying, file exports, JSON viewing, searching, and cell inspection.
- Refresh completion metadata for all attached databases at startup, when switching databases, and after catalog changes.
- Show query errors as plain, selectable text in the results area.

### Fixed

- Clear stale results and result controls after a failed query.
- Correct application menu placement and View menu actions.
- Improve macOS export filename extension handling in the native save dialog.

## [0.2.0] - 2026-12-07

### Added

- Project landing page under `website/` with live GitHub release installer detection, interactive theme gallery, and GitHub Pages deployment workflow.
- Dark theme for the project website with a top navigation toggle, system appearance detection, `localStorage` persistence, and hero screenshot synchronization.
- Higher `Max Rows` query limit presets (`2M`, `5M`, and `10M`) in the query toolbar menu.
- Native UI zoom support (`50%`–`300%`) wired to the `View` menu (`Actual Size`, `Zoom In`, `Zoom Out`) and keyboard shortcuts (`Cmd/Ctrl+0`, `Cmd/Ctrl++`/`=`, `Cmd/Ctrl+-`), persisted via `appearance.zoom` in `config.yaml`.
- Clickable zoom level indicator in the workspace footer bar when zoom is not `100%`, with a popover menu to select a preset or reset zoom.
- Classic frosted-glass backdrop (`internal/components/frosted`) for select dropdowns, toolbar popover menus, self-drawn context menus, and the Quick Open panel, with automatic opaque fallback when Reduce Transparency is enabled.
- Dynamic display scale detection for both the main and Settings windows (`OnMove`, `OnResize`, `OnDisplaysChanged`).

### Changed

- Format row and column counts in the Results header summary with thousand separators.
- Display thousand-separated row limits as right-aligned trailing labels in the `Max Rows` submenu.
- Switch menu and select dropdown selection indicators from radio dots to checkmarks (`✓`) and make menu panels and rows more compact.
- Clamp border and divider widths to a minimum of `1px` on non-HiDPI displays (`scale < 2`) while preserving `0.5` hairlines on HiDPI displays.
- Replace whole-row click-to-copy on executed SQL in the footer bar with a trailing copy button revealed on hover.

## [0.1.0] - 2026-12-05

### Added

- Native, GPU-rendered desktop SQL client for DuckDB, built with Go and MyGo.
- SQL editor with multiple query tabs, completion, saved queries, and query history.
- Database attachment and exploration of schemas, tables, and columns.
- SQL query execution with cancellation support.
- Query results in a data grid or JSON view, with value search and cell inspection.
- Query result export to CSV, JSON, and NDJSON.
- Custom result column renderers, including images and badges.
- DuckDB extension installation and loading from the app.
- Twelve built-in themes with system, light, and dark appearance modes.
- Custom folder themes with JSONC support, built-in theme inheritance, live reload, and VS Code color theme compatibility.
- Application updates backed by GitHub Releases, with signed update archives.
- GitHub Actions release builds for macOS and Linux on amd64 and arm64, and Windows on amd64.
- Development scripts, theme and column renderer documentation, and macOS installation instructions.

[Unreleased]: https://github.com/mengdu/duckcat/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/mengdu/duckcat/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/mengdu/duckcat/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/mengdu/duckcat/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/mengdu/duckcat/releases/tag/v0.1.0
