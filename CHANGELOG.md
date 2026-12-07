# Changelog

All notable changes to Duckcat will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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

[Unreleased]: https://github.com/mengdu/duckcat/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/mengdu/duckcat/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/mengdu/duckcat/releases/tag/v0.1.0
