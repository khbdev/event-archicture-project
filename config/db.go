package config

import (
    "database/sql"
    _ "github.com/go-sql-driver/mysql"
    "log"
)

func NewMySQL() *sql.DB {
    dsn := "root:yangi_parol@tcp(127.0.0.1:3306)/event"
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        log.Fatal(err)
    }
    if err := db.Ping(); err != nil {
        log.Fatal(err)
    }
    return db
}
