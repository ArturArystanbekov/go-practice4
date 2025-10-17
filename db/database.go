package db

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func Connect() *sqlx.DB {
	dsn := "user=user password=password dbname=mydatabase sslmode=disable host=localhost port=5430"

	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		log.Fatalln("Connection error:", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalln("The database is not responding:", err)
	}

	fmt.Println("Connection to the database established!")
	return db
}
