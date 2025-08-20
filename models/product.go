package models

import (
	"gorm.io/gorm"
)

type Category struct {
	gorm.Model

	CategoryName string `json:"category_name" gorm:"not null" validate:"required"`
}

type Product struct {
	gorm.Model

	CategoryID  uint    `json:"category_id"`
	ProductName string  `json:"product_name" gorm:"not null" validate:"required"`
	Country     string  `json:"country" gorm:"not null" validate:"required"`
	Description string  `json:"description" gorm:"default=''"`
	Brand       string  `json:"brand" gorm:"not null" validate:"required"`
	Stock       uint64  `json:"stock" gorm:"not null" validate:"required"`
	Price       float64 `json:"price" gorm:"not null" validate:"required"`
	Rating      float64 `json:"rating" gorm:"default=0"`
	RatingCount uint    `json:"rating_count" gorm:"default=0"`
	Image       string  `json:"image" gorm:"default=''"`

	Review   []Review `gorm:"foreignKey:ProductID"`
	Category Category `gorm:"foreignKey:CategoryID"`
}

type GPU struct {
	gorm.Model

	ProductID uint `json:"product_id"`

	CoreClock        float64 `json:"core_clock" gorm:"not null" validate:"required"`
	BoostClock       float64 `json:"boost_clock" gorm:"not null" validate:"required"`
	MemoryType       string  `json:"memory_type" gorm:"not null" validate:"required"`
	MemorySize       float64 `json:"memory_size" gorm:"not null" validate:"required"`
	PowerConsumption float64 `json:"power_consumption" gorm:"not null" validate:"required"`
	InputInterface   string  `json:"input_interface" gorm:"not null" validate:"required"`
	CoolingSystem    string  `json:"cooling_system" gorm:"not null" validate:"required"`
	OutputPorts      string  `json:"output_ports" gorm:"not null" validate:"required"`
	Monitors         int64   `json:"monitors" gorm:"not null" validate:"required"`

	Product Product `gorm:"foreignKey:ProductID"`
}

type CPU struct {
	gorm.Model

	ProductID uint `json:"product_id"`

	Socket           string  `json:"socket" gorm:"not null" validate:"required"`
	CoreCount        uint    `json:"core_count" gorm:"not null" validate:"required"`
	ThreadCount      uint    `json:"thread_count" gorm:"not null" validate:"required"`
	BaseClock        float64 `json:"base_clock" gorm:"not null" validate:"required"`
	BoostClock       float64 `json:"boost_clock" gorm:"not null" validate:"required"`
	CacheSize        float64 `json:"cache_size" gorm:"not null" validate:"required"`
	PowerConsumption float64 `json:"power_consumption" gorm:"not null" validate:"required"`

	Product Product `gorm:"foreignKey:ProductID"`
}

type RAM struct {
	gorm.Model

	ProductID uint `json:"product_id"`

	Capacity     float64 `json:"capacity" gorm:"not null" validate:"required"`
	Speed        float64 `json:"speed" gorm:"not null" validate:"required"`
	MemoryType   string  `json:"memory_type" gorm:"not null" validate:"required"`
	CasLatency   float64 `json:"cas_latency" gorm:"not null" validate:"required"`
	Voltage      float64 `json:"voltage" gorm:"not null" validate:"required"`
	HeatSpreader string  `json:"heat_spreader" gorm:"not null" validate:"required"`

	Product Product `gorm:"foreignKey:ProductID"`
}

type SSD struct {
	gorm.Model

	ProductID uint `json:"product_id"`

	Capacity       float64 `json:"capacity" gorm:"not null" validate:"required"`
	InputInterface string  `json:"input_interface" gorm:"not null" validate:"required"`
	FormFactor     string  `json:"form_factor" gorm:"not null" validate:"required"`
	ReadSpeed      float64 `json:"read_speed" gorm:"not null" validate:"required"`
	WriteSpeed     float64 `json:"write_speed" gorm:"not null" validate:"required"`
	Endurance      float64 `json:"endurance" gorm:"not null" validate:"required"`
	Encryption     string  `json:"encryption" gorm:"not null" validate:"required"`

	Product Product `gorm:"foreignKey:ProductID"`
}

type HDD struct {
	gorm.Model

	ProductID uint `json:"product_id"`

	Capacity         float64 `json:"capacity" gorm:"not null" validate:"required"`
	InputInterface   string  `json:"input_interface" gorm:"not null" validate:"required"`
	FormFactor       string  `json:"form_factor" gorm:"not null" validate:"required"`
	BufferSize       float64 `json:"buffer_size" gorm:"not null" validate:"required"`
	RotationSpeed    float64 `json:"rotation_speed" gorm:"not null" validate:"required"`
	TransferRate     float64 `json:"transfer_rate" gorm:"not null" validate:"required"`
	SeekTime         float64 `json:"seek_time" gorm:"not null" validate:"required"`
	PowerConsumption float64 `json:"power_consumption" gorm:"not null" validate:"required"`

	Product Product `gorm:"foreignKey:ProductID"`
}

type Review struct {
	gorm.Model

	ProductID uint   `json:"product_id"`
	UserID    uint   `json:"user_id"`
	Message   string `json:"message" gorm:"not null" validate:"required"`

	User    User    `gorm:"ForeignKey:UserID"`
	Product Product `gorm:"ForeignKey:ProductID"`
}

type Rating struct {
	gorm.Model

	ProductID uint  `json:"product_id"`
	UserID    uint  `json:"user_id"`
	Rating    uint8 `json:"rating" gorm:"not null" validate:"required"`

	User    User    `gorm:"ForeignKey:UserID"`
	Product Product `gorm:"ForeignKey:ProductID"`
}
