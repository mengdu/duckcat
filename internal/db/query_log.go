package db

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	DefaultQueryLogLimit = 200
	MaxQueryLogLimit     = 5000
)

type QueryLogParams struct {
	Level   string
	Keyword string
	Limit   int
}

type QueryLog struct {
	Ts       string
	Level    string
	Msg      string
	SQL      string
	Panel    string
	Database string
	Schema   string
	Used     int64
	Rows     int64
	Fields   int64
	Err      string
}

// GetQueryLogs reads querylog entries directly from the configured log file.
func (d *DB) GetQueryLogs(params QueryLogParams) ([]QueryLog, error) {
	if d == nil {
		return nil, errors.New("database is not initialized")
	}
	return d.GetQueryLogsFromFile(d.logFile, params)
}

// GetQueryLogsFromFile reads querylog entries from logFile using DuckDB's read_json.
// It queries d.DB directly rather than d.Query so reading logs never emits another querylog entry.
func (d *DB) GetQueryLogsFromFile(logFile string, params QueryLogParams) ([]QueryLog, error) {
	if d == nil || d.DB == nil {
		return nil, errors.New("database is not initialized")
	}

	logFile = strings.TrimSpace(logFile)
	if logFile == "" {
		return []QueryLog{}, nil
	}

	info, err := os.Stat(logFile)
	if errors.Is(err, os.ErrNotExist) {
		return []QueryLog{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("stat query log file: %w", err)
	}
	if info.Size() == 0 {
		return []QueryLog{}, nil
	}

	limit := params.Limit
	if limit <= 0 {
		limit = DefaultQueryLogLimit
	} else if limit > MaxQueryLogLimit {
		limit = MaxQueryLogLimit
	}

	level := strings.TrimSpace(params.Level)
	keyword := strings.TrimSpace(params.Keyword)

	rows, err := d.DB.QueryContext(context.Background(), `
	select
		coalesce(ts, ''),
		coalesce(level, ''),
		coalesce(msg, ''),
		coalesce(panel, ''),
		coalesce("database", dbname, ''),
		coalesce(schema, ''),
		coalesce(sql, ''),
		coalesce(fields, -1),
		coalesce(rows, -1),
		coalesce(used, -1),
		coalesce(err, '')
	from (
		select
			*,
			row_number() over () as _line_no
		from read_json(?,
			format = 'newline_delimited',
			ignore_errors = true,
			columns = {
				ts: 'VARCHAR',
				level: 'VARCHAR',
				msg: 'VARCHAR',
				panel: 'VARCHAR',
				database: 'VARCHAR',
				dbname: 'VARCHAR',
				schema: 'VARCHAR',
				sql: 'VARCHAR',
				fields: 'BIGINT',
				rows: 'BIGINT',
				used: 'BIGINT',
				err: 'VARCHAR'
			}
		)
	)
	where
		msg = 'querylog'
		and (? = '' or lower(coalesce("level", '')) = lower(?))
		and (? = ''
			or contains(lower(coalesce("sql", '')), lower(?))
			or contains(lower(coalesce("err", '')), lower(?))
			or contains(lower(coalesce("database", dbname, '')), lower(?))
		)
	order by try_cast("ts" as TIMESTAMPTZ) desc nulls last, "ts" desc, _line_no desc
	limit ?`, logFile, level, level, keyword, keyword, keyword, keyword, limit)
	if err != nil {
		return nil, fmt.Errorf("query logs: %w", err)
	}

	logs, err := ScanRows(rows, func(v *QueryLog) []any {
		return []any{
			&v.Ts,
			&v.Level,
			&v.Msg,
			&v.Panel,
			&v.Database,
			&v.Schema,
			&v.SQL,
			&v.Fields,
			&v.Rows,
			&v.Used,
			&v.Err,
		}
	})
	if err != nil {
		return nil, fmt.Errorf("scan query logs: %w", err)
	}
	return logs, nil
}
