# Changelog

All notable changes to Duckcat will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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

[Unreleased]: https://github.com/mengdu/duckcat/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/mengdu/duckcat/releases/tag/v0.1.0
