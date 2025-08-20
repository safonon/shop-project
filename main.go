package main

import (
	"ShopProject/config"
	"ShopProject/database"
	"ShopProject/routes"
	"log"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

var Engine = gin.Default()

func init() {
	var err error
	database.DB, err = database.SetDB(config.GetScheme().GetConnectionString())
	if err != nil {
		log.Fatal("Cannot connect to database")
	}
}

func main() {
	gin.SetMode(gin.DebugMode)
	routes.UserRoutes(Engine)
	routes.AdminRoutes(Engine)
	routes.AllRoutes(Engine)

	var paths []string
	adminPaths, _ := filepath.Glob("templates/admin/*.html")
	userPaths, _ := filepath.Glob("templates/*.html")
	paths = append(paths, append(adminPaths, userPaths...)...)

	Engine.LoadHTMLFiles(paths...)
	Engine.Static("/static", "./static")

	err := Engine.Run(":8081")
	if err != nil {
		panic(err)
	}

}
