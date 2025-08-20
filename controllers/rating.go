package controllers

import (
	"ShopProject/database"
	"ShopProject/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func UserRatingProductByID(c *gin.Context) {
	UserID, err := strconv.ParseUint(c.GetString("userid"), 10, 64)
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

	var data models.RatingRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	var product models.Product
	if err := database.DB.Preload("Category").First(&product, ProductID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to find product",
			"detail": err.Error(),
		})
		return
	}

	var rating models.Rating
	err = database.DB.Where("product_id = ? AND user_id = ?", ProductID, UserID).First(&rating).Error
	if err != nil {
		// Create a new rating record for the user if it doesn't exist
		newRating := models.Rating{
			UserID:    uint(UserID),
			ProductID: uint(ProductID),
			Rating:    data.Rating,
		}
		if err := database.DB.Create(&newRating).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":  "Failed to create rating",
				"detail": err.Error(),
			})
			return
		}

		updatedRating := (product.Rating*float64(product.RatingCount) + float64(data.Rating)) / (float64(product.RatingCount) + 1)
		product.Rating = updatedRating
		product.RatingCount += 1
	} else {
		updatedRating := (product.Rating*float64(product.RatingCount) - float64(rating.Rating) + float64(data.Rating)) / float64(product.RatingCount)
		product.Rating = updatedRating

		// Update the existing rating record for the user
		rating.Rating = data.Rating // Set the new rating value based on the user's input

		if err := database.DB.Save(&rating).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":  "Failed to update rating",
				"detail": err.Error(),
			})
			return
		}
	}

	if err := database.DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to update product",
			"detail": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/products/"+product.Category.CategoryName+"/"+strconv.Itoa(int(ProductID)))

}
