package db

import (
	"database/sql"
	"log"
		_ "github.com/go-sql-driver/mysql"
)



func ConnectionDB() *sql.DB {
	db, err := sql.Open("mysql", "root:yangi_parol@tcp(127.0.0.1:3306)/crudcli")
	if err != nil {
		log.Fatal("DB ulanish xatolik", err)
	}

	err = db.Ping()
	if err != nil {
	  log.Fatal("ping ishlamadi", err)
	}
	return  db
}