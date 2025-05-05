package models

import (
	"fmt"

	"github.com/hardikkum444/GrimGaurd/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDb() (*gorm.DB, error) {
	DbConfig := config.NewDbConfig()

	dsn := fmt.Sprintf("user=%s password=%s dbname=%s host=%s port=%s sslmode=disable", DbConfig.DbUsername, DbConfig.DbPassword, DbConfig.DbName, DbConfig.DbHost, DbConfig.DbPort)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&User{}); err != nil {
		return nil, err
	}

	return db, nil
}
