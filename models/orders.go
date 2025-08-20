package models

import (
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model

	UserID     uint    `json:"user_id"`
	AddressID  uint    `json:"address_id"`
	TotalPrice float64 `json:"total_price"`

	Products []OrderProduct `gorm:"many2many:order_products;" json:"products"`
	User     User           `gorm:"foreignKey:UserID"`
	Address  Address        `gorm:"foreignKey:AddressID"`
}

type OrderProduct struct {
	gorm.Model

	OrderID   uint `json:"order_id"`
	ProductID uint `json:"product_id"`
	Quantity  uint `json:"quantity" gorm:"not null" validate:"required"`

	Product Product `gorm:"foreignKey:ProductID"`
}
