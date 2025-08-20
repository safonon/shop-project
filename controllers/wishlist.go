package controllers

import (
	"ShopProject/database"
	"ShopProject/middleware"
	"ShopProject/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func UserViewWishList(c *gin.Context) {
	userID, err := strconv.ParseUint(c.GetString("userid"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	var products []models.WishList
	if err := database.DB.Preload("Product").Preload("Product.Category").Find(&products, "user_id = ?", userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update Product",
			"error":   err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "wishList.html", gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"Products":     products,
	})
}

func UserAddToWishList(c *gin.Context) {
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

	var result models.WishList
	if err := database.DB.Where("product_id = ? AND user_id = ?", productID, userID).First(&result).Error; err == nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "already in wish list",
		})
		return
	}

	row := models.WishList{
		ProductID: uint(productID),
		UserID:    uint(userID),
	}

	if err := database.DB.Create(&row).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to create wish list record",
			"error":   err.Error(),
		})
		return
	}

	var product models.Product
	if err := database.DB.Preload("Category").First(&product, "id = ", productID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/user/product/"+product.Category.CategoryName+"/"+strconv.Itoa(int(productID)))
}

func UserRemoveFromWishList(c *gin.Context) {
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

	if err := database.DB.Where("product_id = ? AND user_id = ?", ProductID, userID).Delete(&models.WishList{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete product from wish list",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/user/wish-list")
}
