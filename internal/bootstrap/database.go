package bootstrap

import (
	"fmt"

	"gitlab.com/mgpapikyan/fsongo/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDB(cfg *config.Config) (*gorm.DB, error) {
	fmt.Println("PgDSN:", cfg.PgDSN) // Move the print statement inside the function
	db, err := gorm.Open(postgres.Open(cfg.PgDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("can't connect to pg instance, %v", err)
	}

	return db, nil
}
