package database

import (
    "database/sql"
    "fmt"

    _ "github.com/lib/pq"
)

func Connect(connStr string) (*sql.DB, error) {
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        return nil, err
    }

    if err := db.Ping(); err != nil {
        db.Close()
        return nil, fmt.Errorf("database ping failed: %w", err)
    }

    return db, nil
}
