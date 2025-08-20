package controllers

import (
	"ShopProject/database"
	"ShopProject/middleware"
	"ShopProject/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func UserComparisonPage(c *gin.Context) {
	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
	}

	c.HTML(http.StatusOK, "comparison.html", data)
}

func UserViewComparison(c *gin.Context) {
	userID, err := strconv.ParseUint(c.GetString("userid"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	var productsID []uint
	if err := database.DB.Model(&models.Compression{}).Select("product_id").Find(&productsID, "user_id = ?", userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get products",
			"error":   err.Error(),
		})
		return
	}

	var products []models.Product
	for _, id := range productsID {
		var product models.Product
		if err := database.DB.Find(&product, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Failed to get products",
				"error":   err.Error(),
			})
			return
		}
		products = append(products, product)
	}

	var GPUs []models.GPU
	var CPUs []models.CPU
	var RAMs []models.RAM
	var HDDs []models.HDD
	var SSDs []models.SSD

	for _, product := range products {
		switch product.CategoryID {
		case 1:
			{
				var GPU models.GPU
				err = database.DB.Preload("Product").Where("product_id", product.ID).First(&GPU, "product_id", product.ID).Error
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"message": "Failed to get GPU",
						"error":   err.Error(),
					})
					return
				}
				GPUs = append(GPUs, GPU)
			}
		case 2:
			{
				var CPU models.CPU
				err = database.DB.Preload("Product").Where("product_id", product.ID).First(&CPU, "product_id", product.ID).Error
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"message": "Failed to get CPU",
						"error":   err.Error(),
					})
					return
				}
				CPUs = append(CPUs, CPU)
			}
		case 3:
			{
				var RAM models.RAM
				err = database.DB.Preload("Product").Where("product_id", product.ID).First(&RAM, "product_id", product.ID).Error
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"message": "Failed to get RAM",
						"error":   err.Error(),
					})
					return
				}
				RAMs = append(RAMs, RAM)
			}
		case 4:
			{
				var SSD models.SSD
				err = database.DB.Preload("Product").Where("product_id", product.ID).First(&SSD, "product_id", product.ID).Error
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"message": "Failed to get SSD",
						"error":   err.Error(),
					})
					return
				}
				SSDs = append(SSDs, SSD)
			}

		case 5:
			{
				var HDD models.HDD
				err = database.DB.Preload("Product").Where("product_id", product.ID).First(&HDD, "product_id", product.ID).Error
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"message": "Failed to get HDD",
						"error":   err.Error(),
					})
					return
				}
				HDDs = append(HDDs, HDD)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"GPU":          GPUs,
		"CPU":          CPUs,
		"RAM":          RAMs,
		"SSD":          SSDs,
		"HDD":          HDDs,
	})
}

func UserAddToComparison(c *gin.Context) {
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

	var result models.Compression
	if err := database.DB.Where("product_id = ? AND user_id = ?", productID, userID).First(&result).Error; err == nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "already in compression",
		})
		return
	}

	row := models.Compression{
		ProductID: uint(productID),
		UserID:    uint(userID),
	}

	if err := database.DB.Create(&row).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to create compression record",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func UserRemoveFromComparison(c *gin.Context) {
	ProductID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	if err := database.DB.Where("product_id = ?", ProductID).Delete(&models.Compression{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/user/comparison")
}
