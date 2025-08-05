package mysql

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
	"time"
)

type DB struct {
	db *sql.DB
}

func New() *DB {
	dsn := "gameapp:gameappt0lk2o20@tcp(localhost:3308)/gameapp_db"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}

	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	return &DB{db}
}
