package database

import (
	"ShopProject/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func SetDB(connStr string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN: connStr,
	}), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.Address{},
		&models.Category{},
		&models.Product{},
		&models.CPU{},
		&models.GPU{},
		&models.RAM{},
		&models.HDD{},
		&models.SSD{},
		&models.Review{},
		&models.WishList{},
		&models.Cart{},
		&models.Order{},
		&models.OrderProduct{},
		&models.Compression{},
		&models.Rating{},
	)
	if err != nil {
		return nil, err
	}

	return db, err
}
