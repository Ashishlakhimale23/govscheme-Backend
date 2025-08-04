package utils

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB
var err error
func Connect(){
	connstr := "postgres://postgres:ashishlakhimale23@localhost:5432/govscheme?sslmode=disable"
    DB, err = sql.Open("postgres",connstr)
	if err != nil{
		log.Fatal("Error while connecting to the database",err)
	}
}