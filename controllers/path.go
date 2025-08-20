package controllers

import (
	"ShopProject/database"
	"ShopProject/middleware"
	"ShopProject/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func Home(c *gin.Context) {
	var newProducts []models.Product
	if err := database.DB.Preload("Category").Order("id desc").Limit(5).Find(&newProducts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get data",
			"detail": err.Error(),
		})
		return
	}

	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"products":     newProducts,
	}

	c.HTML(http.StatusOK, "index.html", data)
}

func LogIn(c *gin.Context) {
	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
	}

	c.HTML(http.StatusOK, "login.html", data)
}

func SignUp(c *gin.Context) {
	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
	}

	c.HTML(http.StatusOK, "signup.html", data)
}

func ProductPage(c *gin.Context) {
	categoryStr := c.Query("category")
	category, _ := strconv.Atoi(categoryStr)

	var newProducts []models.Product
	if err := database.DB.Where("category_id", category).Preload("Category").Order("id desc").Limit(10).Find(&newProducts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get data",
			"detail": err.Error(),
		})
		return
	}

	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"products":     newProducts,
	}

	c.HTML(http.StatusOK, "product.html", data)
}

func GPUsPageByID(c *gin.Context) {
	productID, _ := strconv.Atoi(c.Param("id"))

	var gpu models.GPU
	if err := database.DB.Where("product_id = ?", productID).Preload("Product").First(&gpu).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get GPU data",
			"detail": err.Error(),
		})
		return
	}

	var comments []models.Review
	if err := database.DB.Where("product_id = ?", productID).Preload("User").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get comments data",
			"detail": err.Error(),
		})
		return
	}

	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"GPU":          gpu,
		"Comments":     comments,
	}

	c.HTML(http.StatusOK, "GPU.html", data)
}

func CPUsPageByID(c *gin.Context) {
	productID, _ := strconv.Atoi(c.Param("id"))

	var cpu models.CPU
	if err := database.DB.Where("product_id = ?", productID).Preload("Product").First(&cpu).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get data",
			"detail": err.Error(),
		})
		return
	}

	var comments []models.Review
	if err := database.DB.Where("product_id = ?", productID).Preload("User").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get data",
			"detail": err.Error(),
		})
		return
	}

	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"CPU":          cpu,
		"Comments":     comments,
	}

	c.HTML(http.StatusOK, "CPU.html", data)
}

func RAMsPageByID(c *gin.Context) {
	productID, _ := strconv.Atoi(c.Param("id"))

	var ram models.RAM
	if err := database.DB.Where("product_id = ?", productID).Preload("Product").First(&ram).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get data",
			"detail": err.Error(),
		})
		return
	}

	var comments []models.Review
	if err := database.DB.Where("product_id = ?", productID).Preload("User").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get data",
			"detail": err.Error(),
		})
		return
	}

	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"RAM":          ram,
		"Comments":     comments,
	}

	c.HTML(http.StatusOK, "RAM.html", data)
}

func SSDsPageByID(c *gin.Context) {
	productID, _ := strconv.Atoi(c.Param("id"))

	var ssd models.SSD
	if err := database.DB.Where("product_id = ?", productID).Preload("Product").First(&ssd).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get data",
			"detail": err.Error(),
		})
		return
	}

	var comments []models.Review
	if err := database.DB.Where("product_id = ?", productID).Preload("User").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get data",
			"detail": err.Error(),
		})
		return
	}

	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"SSD":          ssd,
		"Comments":     comments,
	}

	c.HTML(http.StatusOK, "SSD.html", data)
}

func HDDsPageByID(c *gin.Context) {
	productID, _ := strconv.Atoi(c.Param("id"))

	var hdd models.HDD
	if err := database.DB.Where("product_id = ?", productID).Preload("Product").First(&hdd).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get data",
			"detail": err.Error(),
		})
		return
	}

	var comments []models.Review
	if err := database.DB.Where("product_id = ?", productID).Preload("User").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get data",
			"detail": err.Error(),
		})
		return
	}

	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"HDD":          hdd,
		"Comments":     comments,
	}

	c.HTML(http.StatusOK, "HDD.html", data)
}
