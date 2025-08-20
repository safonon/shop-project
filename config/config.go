package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Scheme struct {
	Database struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		Dbname   string `json:"dbname"`
		User     string `json:"user"`
		Password string `json:"password"`
		Env      string `json:"env"`
		SSLMode  string `json:"sslmode"`
	} `json:"database"`
}

// GetScheme загружает и возвращает конфигурацию
func GetScheme() *Scheme {
	file, err := os.ReadFile("config/config.json")
	if err != nil {
		panic("Failed to read config.json: " + err.Error())
	}

	var scheme Scheme
	if err := json.Unmarshal(file, &scheme); err != nil {
		panic("Failed to parse config.json: " + err.Error())
	}

	return &scheme
}

// GetConnectionString формирует строку подключения к базе данных
func (s *Scheme) GetConnectionString() string {
	return fmt.Sprintf("host=%s port=%d dbname=%s user=%s password=%s sslmode=%s",
		s.Database.Host, s.Database.Port, s.Database.Dbname, s.Database.User, s.Database.Password, s.Database.SSLMode)
}
