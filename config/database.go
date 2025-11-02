package config

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() {
	// Open("nama driver DB", "username:password@/nama-db?parseTime=true")
	db, err := sql.Open("mysql", "root:@/go-web-api?parseTime=true")
	if err != nil {
		log.Panic(err)
	} else {
		log.Println("Database connected")
	}

	DB = db
}
