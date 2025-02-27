package config

import (
	"database/sql"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitializeDB() (*gorm.DB, error) {

	// Create DB and connect
	dsn := "Healthy:healthy123@tcp(localhost)/healthy?charset=utf8mb4&parseTime=True&loc=Local"

	sqlDB, _ := sql.Open("mysql", dsn)
	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn: sqlDB,
	}), &gorm.Config{})

	if err != nil {
		logger.Errorf("db todo error: %v", err)
		return nil, err
	}
	// Return the DB
	return gormDB, nil
}
