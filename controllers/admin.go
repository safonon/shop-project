package controllers

import (
	"ShopProject/middleware"
	"github.com/gin-gonic/gin"
	"net/http"
)

func AdminPanel(c *gin.Context) {
	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
	}

	c.HTML(http.StatusOK, "admin.html", data)
}

func AdminPanelGPUAddPage(c *gin.Context) {
	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
	}

	c.HTML(http.StatusOK, "addGPU.html", data)
}

func AdminPanelCPUAddPage(c *gin.Context) {
	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
	}

	c.HTML(http.StatusOK, "addCPU.html", data)
}

func AdminPanelRAMAddPage(c *gin.Context) {
	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
	}

	c.HTML(http.StatusOK, "addRAM.html", data)
}

func AdminPanelSSDAddPage(c *gin.Context) {
	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
	}

	c.HTML(http.StatusOK, "addSSD.html", data)
}

func AdminPanelHDDAddPage(c *gin.Context) {
	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
	}

	c.HTML(http.StatusOK, "addHDD.html", data)
}
