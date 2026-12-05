<p align="center">
  <img src="build/appicon.png" width="128" alt="Duckcat application icon" />
</p>

<h1 align="center">Duckcat</h1>

<p align="center">
  A lightweight, cross-platform desktop SQL client powered by
  <a href="https://duckdb.org/">DuckDB</a>.
</p>

Duckcat provides a focused workspace for exploring data, writing SQL, and
inspecting query results. It works with local DuckDB databases and can attach
external DuckDB, MySQL, and PostgreSQL databases through DuckDB extensions.

## Features

- Write SQL in a Monaco-based editor with catalog-aware autocomplete
- Browse databases, schemas, tables, views, and columns
- Attach DuckDB, MySQL, and PostgreSQL databases, including read-only and
  manual connections
- Save reusable query panels with their database and schema context
- Inspect results in a virtualized data grid or expandable JSON view
- Copy selected cells or complete results, and export results as CSV
- Follow the system appearance or choose a light or dark theme
- Run on macOS, Windows, and Linux

## Screenshots

![Duckcat data grid in light and dark themes](preview.png)

![Duckcat JSON result viewer in light and dark themes](preview2.png)

## Development

### Prerequisites

- [Go 1.25](https://go.dev/dl/) or later
- [Node.js](https://nodejs.org/) and [pnpm](https://pnpm.io/)
- [Wails v3 CLI](https://v3.wails.io/getting-started/installation/)

Install the frontend dependencies, then start Duckcat in development mode:

```bash
pnpm --dir frontend install
wails3 dev
```

Wails starts the Vite development server, rebuilds the Go application when
backend files change, and opens the desktop window.

### Build

Build a production binary for the current platform:

```bash
wails3 build
```

Build artifacts are written to `bin/`. To create a platform-native package,
run:

```bash
wails3 package
```

Packaging may require additional platform-specific tools.

## Application Data

Duckcat keeps its local data under `~/.duckcat/`:

| Path | Contents |
| --- | --- |
| `duckcat.db` | The application's local DuckDB database |
| `config.yml` | Saved database attachments and startup extension settings |
| `panels/*.sql` | Saved query panels and their metadata |
| `run.log` | Structured application and query logs |

To inspect recent query history from Duckcat itself:

```sql
select *
from read_json(
  '~/.duckcat/*.log',
  format = 'newline_delimited',
  ignore_errors = true
)
where msg = 'querylog'
order by ts desc
limit 1000;
```

## Tech Stack

- [Go](https://go.dev/) and [DuckDB](https://duckdb.org/)
- [Wails v3](https://v3.wails.io/)
- [React](https://react.dev/) and [TypeScript](https://www.typescriptlang.org/)
- [Vite](https://vite.dev/) and [Tailwind CSS](https://tailwindcss.com/)

## License

Duckcat is available under the [MIT License](LICENSE).
