package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	FirstName string `json:"first_name" gorm:"not null" validate:"required,min=2,max=50"`
	LastName  string `json:"last_name" gorm:"not null" validate:"required,min=2,max=50"`
	Email     string `json:"email" gorm:"not null;unique"  validate:"email,required"`
	Password  string `json:"password" gorm:"not null"  validate:"required"`
	Phone     string `json:"phone" gorm:"default:''"`
	IsBlocked bool   `json:"is_blocked" gorm:"default:false"`
	IsAdmin   bool   `json:"is_admin" gorm:"default:false"`
	AddressID uint   `json:"address_id"`

	Address  Address    `json:"address" gorm:"foreignKey:AddressID"`
	WishList []WishList `json:"wish_list" gorm:"foreignKey:UserID"`
	Cart     []Cart     `json:"cart_item" gorm:"foreignKey:UserID"`
}

type Address struct {
	gorm.Model

	House      string `json:"house" gorm:"default:''" validate:"required"`
	Street     string `json:"street" gorm:"default:''" validate:"required"`
	City       string `json:"city" gorm:"default:''" validate:"required"`
	State      string `json:"state" gorm:"default:''" validate:"required"`
	PostalCode string `json:"postal_code" gorm:"default:''" validate:"required"`
	Country    string `json:"country" gorm:"default:''" validate:"required"`
}

type WishList struct {
	gorm.Model
	UserID    uint `json:"user_id"`
	ProductID uint `json:"product_id"`

	User    User    `json:"user" gorm:"ForeignKey:user_id"`
	Product Product `json:"product" gorm:"ForeignKey:product_id"`
}

type Cart struct {
	gorm.Model
	UserID    uint `json:"user_id"`
	ProductID uint `json:"product_id"`
	Quantity  uint `json:"quantity" gorm:"default:1" validate:"required"`

	Product Product `json:"product" gorm:"ForeignKey:product_id"`
	User    User    `json:"user" gorm:"ForeignKey:user_id"`
}

type Compression struct {
	gorm.Model
	UserID    uint `json:"user_id"`
	ProductID uint `json:"product_id"`

	User    User    `json:"user" gorm:"ForeignKey:user_id"`
	Product Product `json:"product" gorm:"ForeignKey:product_id"`
}
