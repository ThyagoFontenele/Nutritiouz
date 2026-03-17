package config

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitializeDB() (*gorm.DB, error) {
	if err := godotenv.Load(); err != nil {
		logger.Infof(".env not loaded (continuing): %v", err)
	}
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	host := os.Getenv("DB_HOST")
	name := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	if user == "" || pass == "" || host == "" || name == "" || port == "" {
		logger.Errorf("missing required DB env vars: DB_USER, DB_PASS, DB_HOST, DB_NAME, DB_PORT")
		return nil, fmt.Errorf("missing required DB env vars")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=UTC", user, pass, host, port, name)
	fmt.Println(dsn)
	sqlDB, _ := sql.Open("mysql", dsn)
	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn: sqlDB,
	}), &gorm.Config{})

	if err != nil {
		logger.Errorf("db todo error: %v", err)
		return nil, err
	}

	return gormDB, nil
}
