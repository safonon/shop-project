package routes

import (
	"ShopProject/controllers"
	"ShopProject/middleware"
	"github.com/gin-gonic/gin"
)

func AllRoutes(c *gin.Engine) {
	c.GET("/", controllers.Home)
	c.GET("/login", controllers.LogIn)
	c.GET("/signup", controllers.SignUp)

	c.GET("/products/search", controllers.SearchProduct)
	c.GET("/products", controllers.ProductPage)
	c.GET("/products/GPUs/:id", controllers.GPUsPageByID)
	c.GET("/products/CPUs/:id", controllers.CPUsPageByID)
	c.GET("/products/RAMs/:id", controllers.RAMsPageByID)
	c.GET("/products/HDDs/:id", controllers.HDDsPageByID)
	c.GET("/products/SSDs/:id", controllers.SSDsPageByID)

}

func UserRoutes(c *gin.Engine) {
	// User routes
	User := c.Group("/user")

	User.POST("/signup", controllers.UserSignUp)
	User.POST("/login", controllers.UserLogIn)
	User.GET("/logout", middleware.AuthorizeUserOrAdmin, controllers.UserLogOut)

	// Product management routes
	User.PATCH("/product/rating/:id", middleware.AuthorizeUser, controllers.UserRatingProductByID)

	// Comments management routes
	User.POST("/comment/add/:id", middleware.AuthorizeUser, controllers.UserCommentProductByID)

	User.GET("/profile", middleware.AuthorizeUser, controllers.UserShowProfile)
	User.PUT("/profile/edit", middleware.AuthorizeUser, controllers.UserEditProfile)

	User.GET("/wish-list", middleware.AuthorizeUser, controllers.UserViewWishList)
	User.POST("/wish-list/add/:id", middleware.AuthorizeUser, controllers.UserAddToWishList)
	User.DELETE("/wish-list/delete/:id", middleware.AuthorizeUser, controllers.UserRemoveFromWishList)

	User.GET("/cart", middleware.AuthorizeUser, controllers.UserViewCart)
	User.POST("/cart/add/:id", middleware.AuthorizeUser, controllers.UserAddToCart)
	User.DELETE("/cart/delete/:id", middleware.AuthorizeUser, controllers.UserRemoveFromCart)
	User.PATCH("/cart/patch/:id", middleware.AuthorizeUser, controllers.UserChangeQuantityCart)

	User.GET("/comparison", middleware.AuthorizeUser, controllers.UserComparisonPage)
	User.GET("/comparison/get", middleware.AuthorizeUser, controllers.UserViewComparison)
	User.POST("/comparison/add/:id", middleware.AuthorizeUser, controllers.UserAddToComparison)
	User.DELETE("/comparison/delete/:id", middleware.AuthorizeUser, controllers.UserRemoveFromComparison)

	User.GET("/order/add_page", middleware.AuthorizeUser, controllers.UserAddToOrderPage)
	User.GET("/orders", middleware.AuthorizeUser, controllers.UserViewOrders)
	User.POST("/order/add", middleware.AuthorizeUser, controllers.UserAddToOrder)
}

func AdminRoutes(c *gin.Engine) {
	// Admin routes
	Admin := c.Group("/admin")

	Admin.GET("/panel", middleware.AuthorizeAdmin, controllers.AdminPanel)

	// GPU management routes
	Admin.GET("/panel/products/GPUs/add_page", middleware.AuthorizeAdmin, controllers.AdminPanelGPUAddPage)
	Admin.POST("/panel/products/GPUs/add", middleware.AuthorizeAdmin, controllers.AdminAddGPU)
	Admin.PUT("/panel/products/GPUs/edit/:id", middleware.AuthorizeAdmin, controllers.AdminEditGPUByID)
	Admin.DELETE("/panel/products/GPUs/delete/:id", middleware.AuthorizeAdmin, controllers.AdminDeleteGPUByID)

	// CPU management routes
	Admin.GET("/panel/products/CPUs/add_page", middleware.AuthorizeAdmin, controllers.AdminPanelCPUAddPage)
	Admin.POST("/panel/products/CPUs/add", middleware.AuthorizeAdmin, controllers.AdminAddCPU)
	Admin.PUT("/panel/products/CPUs/edit/:id", middleware.AuthorizeAdmin, controllers.AdminEditCPUByID)
	Admin.DELETE("/panel/products/CPUs/delete/:id", middleware.AuthorizeAdmin, controllers.AdminDeleteCPUByID)

	// RAM management routes
	Admin.GET("/panel/products/RAMs/add_page", middleware.AuthorizeAdmin, controllers.AdminPanelRAMAddPage)
	Admin.POST("/panel/products/RAMs/add", middleware.AuthorizeAdmin, controllers.AdminAddRAM)
	Admin.PUT("/panel/products/RAMs/edit/:id", middleware.AuthorizeAdmin, controllers.AdminEditRAMByID)
	Admin.DELETE("/panel/products/RAMs/delete/:id", middleware.AuthorizeAdmin, controllers.AdminDeleteRAMByID)

	// SSD management routes
	Admin.GET("/panel/products/SSDs/add_page", middleware.AuthorizeAdmin, controllers.AdminPanelSSDAddPage)
	Admin.POST("/panel/products/SSDs/add", middleware.AuthorizeAdmin, controllers.AdminAddSSD)
	Admin.PUT("/panel/products/SSDs/edit/:id", middleware.AuthorizeAdmin, controllers.AdminEditSSDByID)
	Admin.DELETE("/panel/products/SSDs/delete/:id", middleware.AuthorizeAdmin, controllers.AdminDeleteSSDByID)

	// HDD management routes
	Admin.GET("/panel/products/HDDs/add_page", middleware.AuthorizeAdmin, controllers.AdminPanelHDDAddPage)
	Admin.POST("/panel/products/HDDs/add", middleware.AuthorizeAdmin, controllers.AdminAddHDD)
	Admin.PUT("/panel/products/HDDs/edit/:id", middleware.AuthorizeAdmin, controllers.AdminEditHDDByID)
	Admin.DELETE("/panel/products/HDDs/delete/:id", middleware.AuthorizeAdmin, controllers.AdminDeleteHDDByID)
}
