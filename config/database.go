package config

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type DBConfig struct {
	Host     string
	DBName   string
	Username string
	Password string
}

func GetDBConfig() *DBConfig {
	return &DBConfig{
		Host:     "localhost",
		DBName:   "db_knight_multiplayers",
		Username: "root",
		Password: "P4ssword.09",
	}
}

func InitDB() (*sql.DB, error) {
	config := GetDBConfig()

	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8&parseTime=true",
		config.Username, config.Password, config.Host, config.DBName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	return db, nil
}
