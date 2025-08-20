package middleware

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"net/http"
	"time"
)

func IsLoggedInAsUser(c *gin.Context) bool {
	cookie, err := c.Cookie("UserAuthorization")
	if err == nil && cookie != "" {
		return true
	}

	return false
}

func IsLoggedInAsAdmin(c *gin.Context) bool {
	cookie, err := c.Cookie("AdminAuthorization")
	if err == nil && cookie != "" {
		return true
	}

	return false
}

func AuthorizeUserOrAdmin(c *gin.Context) {
	// Check if user is authorized as a regular user
	if IsLoggedInAsUser(c) {
		AuthorizeUser(c)
		c.Next()
		return
	}

	// Check if user is authorized as an admin
	if IsLoggedInAsAdmin(c) {
		AuthorizeAdmin(c)
		c.Next()
		return
	}

	// User is not authorized as a regular user or admin, handle the unauthorized access
	c.JSON(http.StatusUnauthorized, gin.H{
		"error": "Unauthorized",
	})
	c.Abort()
}

func AuthorizeUser(c *gin.Context) {
	tokenString, err := c.Cookie("UserAuthorization")

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "Invalid access, user logout",
			"detail": err.Error(),
		})
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return []byte("324gfgtrh"), nil
	})

	if err != nil || !token.Valid {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "error occurred while token generation",
		})
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	exp, ok := claims["exp"].(float64)
	if !ok || float64(time.Now().Unix()) > exp {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	c.Set("userid", userID)
	c.Next()
}

func AuthorizeAdmin(c *gin.Context) {
	tokenString, err := c.Cookie("AdminAuthorization")

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "Invalid access, user logout",
			"detail": err.Error(),
		})
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return []byte("324gfgtrh"), nil
	})

	if err != nil || !token.Valid {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "error occurred while token generation",
		})
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	exp, ok := claims["exp"].(float64)
	if !ok || float64(time.Now().Unix()) > exp {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	adminID, ok := claims["sub"].(string)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	c.Set("adminid", adminID)
	c.Next()
}
