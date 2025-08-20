package controllers

import (
	"ShopProject/database"
	"ShopProject/middleware"
	"ShopProject/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func TotalPrice(products []models.Cart) float64 {
	total := 0.0
	for _, product := range products {
		total += product.Product.Price * float64(product.Quantity)
	}

	return total
}

func UserViewCart(c *gin.Context) {
	userID, err := strconv.ParseUint(c.GetString("userid"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	var products []models.Cart
	if err := database.DB.Preload("Product").Preload("Product.Category").Find(&products, "user_id = ?", userID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Cannot get data from database",
			"message": err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "cart.html", gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"Products":     products,
		"TotalPrice":   TotalPrice(products),
	})
}

func UserAddToCart(c *gin.Context) {
	userID, err := strconv.ParseUint(c.GetString("userid"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	productID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	var result models.Cart
	if err := database.DB.Where("product_id = ? AND user_id = ?", productID, userID).First(&result).Error; err == nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "already in cart",
		})
		return
	}

	row := models.Cart{
		ProductID: uint(productID),
		UserID:    uint(userID),
	}

	if err := database.DB.Create(&row).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to create cart record",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func UserRemoveFromCart(c *gin.Context) {
	ProductID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	userID, err := strconv.ParseUint(c.GetString("userid"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	if err := database.DB.Where("product_id = ? AND user_id = ?", ProductID, userID).Delete(&models.Cart{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/user/cart")
}

func UserChangeQuantityCart(c *gin.Context) {
	Quantity, err := strconv.ParseUint(c.Query("quantity"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	ProductID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	userID, err := strconv.ParseUint(c.GetString("userid"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	var cart models.Cart
	if err := database.DB.Where("product_id = ? AND user_id = ?", ProductID, userID).First(&cart).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to find cart",
			"error":   err.Error(),
		})
		return
	}

	cart.Quantity = uint(Quantity)

	if err := database.DB.Save(&cart).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to save cart",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/user/cart")
}
