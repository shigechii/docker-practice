package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var mysqlDB *sql.DB

func newMysqlDB() (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("MYSQL_USER"), os.Getenv("MYSQL_PASSWORD"),
		os.Getenv("MYSQL_HOST"), os.Getenv("MYSQL_PORT"), os.Getenv("MYSQL_DATABASE"))

	mysqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}
	if err := mysqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("db.Ping: %w", err)
	}
	return mysqlDB, nil
}

func GetMySQLDB() (*sql.DB, error) {
	if mysqlDB != nil {
		return mysqlDB, nil
	}
	d, err := newMysqlDB()
	if err != nil {
		return nil, err
	}
	mysqlDB = d
	return mysqlDB, nil
}
