package clickhouse

import (
	"database/sql"
	"errors"

	_ "github.com/ClickHouse/clickhouse-go/v2"
)

func Open(dsn string) (*sql.DB, error) {
	if dsn == "" {
		return nil, errors.New("clickhouse dsn is empty")
	}

	return sql.Open("clickhouse", dsn)
}
