package database

import (
	"database/sql"
	"log"
	"strings"

	_ "github.com/lib/pq"
)

func InitDB(connection string) (*sql.DB, error) {
	connection = strings.Trim(connection, "\"")
	db, err := sql.Open("postgres", connection)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	log.Println("database connected")
	return db, nil
}
