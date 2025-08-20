package controllers

import (
	"ShopProject/database"
	"ShopProject/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func UserCommentProductByID(c *gin.Context) {
	userID, err := strconv.ParseUint(c.GetString("userid"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	ProductID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid parameter",
		})
		return
	}

	var product models.Product
	if err := database.DB.Preload("Category").First(&product, "id = ?", ProductID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to post comment",
			"detail": err.Error(),
		})
		return
	}

	var data models.CommentRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	comment := models.Review{
		ProductID: uint(ProductID),
		UserID:    uint(userID),
		Message:   data.Message,
	}

	if err := database.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to post comment",
			"detail": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/products/"+product.Category.CategoryName+"/"+strconv.Itoa(int(ProductID)))
}
