package database

import (
	"database/sql"

	_ "github.com/lib/pq"
)

type Connection struct {
	*sql.DB
}

func NewDatabase() *Connection {
	db, err := sql.Open("postgres", "host=localhost dbname=auth_db user=myuser password=mypassword sslmode=disable connect_timeout=5")
	if err != nil {
		panic("Database no init")
	}
	return &Connection{db}
}
