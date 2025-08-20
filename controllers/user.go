package controllers

import (
	"ShopProject/authorization"
	"ShopProject/database"
	"ShopProject/middleware"
	"ShopProject/models"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func UserSignUp(c *gin.Context) {
	var data models.UserSignUpRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	var existingUser models.User
	if err := database.DB.
		Where("email = ?", data.Email).
		First(&existingUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// User does not exist, continue sign-up process
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Failed to hash password",
				})
				return
			}

			var newAddress models.Address
			result := database.DB.Create(&newAddress)
			if err := result.Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":  "Failed to create address",
					"detail": err.Error(),
				})
				return
			}

			newUser := models.User{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				Email:     data.Email,
				Password:  string(hashedPassword),
				AddressID: newAddress.ID,
			}

			if err := database.DB.
				Create(&newUser).
				Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":  "Failed to create user",
					"detail": err.Error(),
				})
				return
			}

			c.Redirect(http.StatusMovedPermanently, "/")
		} else {
			// Error occurred while retrieving user data
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve user data",
			})
			return
		}
	} else {
		// User already exists
		c.JSON(http.StatusConflict, gin.H{
			"error": "User already exists",
		})
	}
}

func UserLogIn(c *gin.Context) {
	type userLoginRequest struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	var request userLoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	var user models.User
	if result := database.DB.
		Where("email = ?", request.Email).
		First(&user).
		Error; result != nil {
		if errors.Is(result, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "User does not exist",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve user data",
			})
		}
		return
	}

	if user.IsBlocked {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User is blocked",
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Password is incorrect",
		})
		return
	}

	token, err := authorization.GenerateToken(strconv.Itoa(int(user.ID)))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate token",
		})
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)

	if user.IsAdmin {
		c.SetCookie("AdminAuthorization", token, 3600*24*30, "", "", false, true)
	} else {
		c.SetCookie("UserAuthorization", token, 3600*24*30, "", "", false, true)
	}

	c.Redirect(http.StatusMovedPermanently, "/")
}

func UserLogOut(c *gin.Context) {
	c.SetCookie("UserAuthorization", "", -1, "/", "localhost", false, true)
	c.SetCookie("AdminAuthorization", "", -1, "/", "localhost", false, true)

	// Add cache-control headers
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	c.Redirect(http.StatusMovedPermanently, "/")
}

func UserShowProfile(c *gin.Context) {
	userID, err := strconv.Atoi(c.GetString("userid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "error in string conversion",
		})
		return
	}

	var userData models.User
	if err := database.DB.
		Where("id = ?", userID).
		First(&userData).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "user not exist",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to retried user data",
				"error":   err.Error(),
			})
		}
		return
	}

	var addressData models.Address
	if err := database.DB.
		Where("id = ?", userData.AddressID).
		First(&addressData).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "user not exist",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to retried address data",
				"error":   err.Error(),
			})
		}
		return
	}

	c.HTML(http.StatusOK, "profile.html", gin.H{
		"IsAuthorized": middleware.IsLoggedInAsUser(c) || middleware.IsLoggedInAsAdmin(c),
		"isAdmin":      middleware.IsLoggedInAsAdmin(c),
		"first_name":   userData.FirstName,
		"last_name":    userData.LastName,
		"email":        userData.Email,
		"phone":        userData.Phone,
		"house":        addressData.House,
		"street":       addressData.Street,
		"city":         addressData.City,
		"state":        addressData.State,
		"postal_code":  addressData.PostalCode,
		"country":      addressData.Country,
	})
}

func UserEditProfile(c *gin.Context) {
	var userEnterData models.UserDataRequest
	if err := c.ShouldBindJSON(&userEnterData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	userID, err := strconv.Atoi(c.GetString("userid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Error in string conversion",
		})
		return
	}

	var existingUser models.User
	if err := database.DB.
		Where("id = ?", userID).
		First(&existingUser).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "User does not exist",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve user data",
			})
		}
		return
	}

	var existingAddress models.Address
	if err := database.DB.
		Where("id = ?", existingUser.AddressID).
		First(&existingAddress).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "User does not exist",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve user data",
			})
		}
		return
	}

	existingUser.FirstName = userEnterData.FirstName
	existingUser.LastName = userEnterData.LastName
	existingUser.Email = userEnterData.Email
	existingUser.Phone = userEnterData.Phone

	existingAddress.House = userEnterData.House
	existingAddress.Street = userEnterData.Street
	existingAddress.City = userEnterData.City
	existingAddress.State = userEnterData.State
	existingAddress.PostalCode = userEnterData.PostalCode
	existingAddress.Country = userEnterData.Country

	if err := database.DB.
		Save(&existingUser); err == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":  "Failed to update user data",
			"detail": err.Error,
		})
		return
	}

	if err := database.DB.
		Save(&existingAddress); err == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":  "Failed to update user data",
			"detail": err.Error,
		})
		return
	}

	c.Redirect(http.StatusMovedPermanently, "/user/profile")
}
