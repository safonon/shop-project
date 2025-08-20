package controllers

import (
	"ShopProject/database"
	"ShopProject/middleware"
	"ShopProject/models"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func UserAddToOrderPage(c *gin.Context) {
	userID, err := strconv.Atoi(c.GetString("userid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	var user models.User
	if err := database.DB.Preload("Address").First(&user, "id = ?", userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get user",
			"detail": err.Error(),
		})
		return
	}

	var products []models.Cart
	if err := database.DB.Preload("Product").Preload("Product.Category").Find(&products, "user_id = ?", userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get products",
			"detail": err.Error(),
		})
		return
	}

	data := gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"Products":     products,
		"User":         user,
		"TotalPrice":   TotalPrice(products),
	}

	c.HTML(http.StatusOK, "newOrder.html", data)
}

func UserViewOrders(c *gin.Context) {
	UserID, err := strconv.Atoi(c.GetString("userid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	type response struct {
		Order   models.Order          `json:"order"`
		Product []models.OrderProduct `json:"product"`
	}

	var orders []models.Order
	if err := database.DB.Preload("User").Preload("Address").Find(&orders, "user_id = ?", UserID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to get products",
			"detail": err.Error(),
		})
		return
	}

	var responses []response
	for _, order := range orders {
		var product []models.OrderProduct
		if err := database.DB.Preload("Product").Find(&product, "order_id = ?", order.ID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":  "Failed to get products",
				"detail": err.Error(),
			})
			return
		}
		fmt.Printf("%+v\n\n\n%+v", order, product)

		record := response{
			Order:   order,
			Product: product,
		}

		responses = append(responses, record)
	}

	c.HTML(http.StatusOK, "orders.html", gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"Response":     responses,
	})

}

func UserAddToOrder(c *gin.Context) {
	userID, err := strconv.Atoi(c.GetString("userid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "error in string conversion",
		})
		return
	}

	var request models.UserDataRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	address := models.Address{
		House:      request.House,
		Street:     request.Street,
		City:       request.City,
		State:      request.State,
		PostalCode: request.PostalCode,
		Country:    request.Country,
	}

	if err := database.DB.Create(&address).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to create address",
			"detail": err.Error(),
		})
		return
	}

	var products []models.Cart
	if err := database.DB.Preload("Product").Where("user_id = ?", userID).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to fetch products",
			"error":   err.Error(),
		})
		return
	}

	order := models.Order{
		UserID:     uint(userID),
		AddressID:  address.ID,
		TotalPrice: TotalPrice(products),
	}

	if err := database.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to create address",
			"detail": err.Error(),
		})
		return
	}

	for _, product := range products {
		record := models.OrderProduct{
			OrderID:   order.ID,
			ProductID: product.ProductID,
			Quantity:  product.Quantity,
		}

		if err := database.DB.Create(&record).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":  "Failed to create address",
				"detail": err.Error(),
			})
			return
		}
	}

	for _, product := range products {
		if err := database.DB.Delete(&product).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":  "Failed to create address",
				"detail": err.Error(),
			})
			return
		}
	}

	c.Redirect(http.StatusPermanentRedirect, "/user/cart")
}
