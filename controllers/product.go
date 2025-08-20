package controllers

import (
	"ShopProject/database"
	"ShopProject/models"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func ParseFloat(str string) float64 {
	data, _ := strconv.ParseFloat(str, 10)
	return data
}

func ParseInt(str string) int64 {
	data, _ := strconv.Atoi(str)
	return int64(data)
}

func ParseUint(str string) uint64 {
	data, _ := strconv.ParseUint(str, 10, 64)
	return data
}

func ParseCategory(str string) uint {
	switch str {
	case "Видеокарта":
		return 1
	case "Процессор":
		return 2
	case "Память":
		return 3
	case "SSD":
		return 4
	case "HDD":
		return 5
	}

	return 0
}

func saveImage(base64String string, productName string, category string) string {
	if base64String == "" {
		return "static/assets/images/placeholder.jpg"
	}

	prefixes := []string{"data:image/png;base64,", "data:image/jpeg;base64,", "data:image/webp;base64,"}
	var extension string
	for _, prefix := range prefixes {
		if strings.HasPrefix(base64String, prefix) {
			base64String = base64String[len(prefix):]
			extension = prefix[11:strings.Index(prefix, ";")]
			break
		}
	}

	decodedBytes, err := base64.StdEncoding.DecodeString(base64String)
	if err != nil {
		fmt.Println("Error decoding base64 string:", err)
		return "static/assets/images/placeholder.jpg"
	}

	folderPath := filepath.ToSlash(filepath.Join("static/assets/images", category))
	fileName := filepath.ToSlash(filepath.Join(folderPath, "image_"+strings.ReplaceAll(productName, " ", "_")))
	if extension != "" {
		fileName = fileName + "." + extension
	}

	if err := os.MkdirAll(folderPath, 0755); err != nil {
		fmt.Println("Error creating folder path:", err)
		return "static/assets/images/placeholder.jpg"
	}

	err = os.WriteFile(fileName, decodedBytes, 0644)
	if err != nil {
		fmt.Println("Error saving image:", err)
		return "static/assets/images/placeholder.jpg"
	}
	return fileName
}

func deleteImage(filePath string) {
	err := os.Remove(filePath)
	if err != nil {
		fmt.Printf("Failed to delete file: %v\n", err)
		return
	}
}

func SearchProduct(c *gin.Context) {
	offsetStr := c.Query("offset")
	limitStr := c.Query("limit")
	sortField := c.Query("sortField")
	sortOrder := c.Query("sortOrder")
	searchField := c.Query("searchField")
	categoryStr := c.Query("category")

	var offset int
	if offsetStr != "" {
		offset, _ = strconv.Atoi(offsetStr)
	} else {
		offset = 0
	}

	var limit int
	if limitStr != "" {
		limit, _ = strconv.Atoi(limitStr)
	} else {
		limit = 10
	}

	category, _ := strconv.Atoi(categoryStr)

	if sortField == "" {
		sortField = "id"
	}
	if sortOrder == "" {
		sortOrder = "DESC"
	}

	var data []models.Product
	query := database.DB.Where("category_id", category).Preload("Category").Offset(offset).Limit(limit).Order(sortField + " " + sortOrder)
	if searchField != "" {
		query = query.Where("product_name LIKE ?", "%"+searchField+"%")
	}
	if err := query.Find(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to search",
		})
		return
	}

	c.JSON(http.StatusOK, data)
}

func AdminAddGPU(c *gin.Context) {
	var data models.RequestGPU
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	gpu := models.GPU{
		Product: models.Product{
			ProductName: data.Product.ProductName,
			CategoryID:  ParseCategory(data.Product.Category),
			Country:     data.Product.Country,
			Description: data.Product.Description,
			Brand:       data.Product.Brand,
			Stock:       ParseUint(data.Product.Stock),
			Price:       ParseFloat(data.Product.Price),
			Image:       saveImage(data.Product.Image, data.Product.ProductName, "GPUs"),
		},

		CoreClock:        ParseFloat(data.CoreClock),
		BoostClock:       ParseFloat(data.BoostClock),
		MemoryType:       data.MemoryType,
		MemorySize:       ParseFloat(data.MemorySize),
		PowerConsumption: ParseFloat(data.PowerConsumption),
		InputInterface:   data.InputInterface,
		CoolingSystem:    data.CoolingSystem,
		OutputPorts:      data.OutputPorts,
		Monitors:         ParseInt(data.Monitors),
	}

	if err := database.DB.Create(&gpu).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to create GPU",
			"detail": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusMovedPermanently, "/admin/panel/products/GPUs/add_page")
}

func AdminEditGPUByID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid GPU ID",
		})
		return
	}

	var existingGPU models.GPU
	if err := database.DB.Preload("Product").First(&existingGPU, "product_id = ?", productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "GPU not found",
			"error":   err.Error(),
		})
		return
	}

	// Parse the request body to get the updated GPU data
	var data models.RequestGPU
	if err := c.ShouldBindJSON(&data); err != nil {
		fmt.Printf("%v", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid GPU data",
			"error":   err.Error(),
		})
		return
	}

	existingGPU.Product.ProductName = data.Product.ProductName
	existingGPU.Product.Country = data.Product.Country
	existingGPU.Product.Description = data.Product.Description
	existingGPU.Product.Brand = data.Product.Brand
	existingGPU.Product.Stock = ParseUint(data.Product.Stock)
	existingGPU.Product.Price = ParseFloat(data.Product.Price)

	existingGPU.CoreClock = ParseFloat(data.CoreClock)
	existingGPU.BoostClock = ParseFloat(data.BoostClock)
	existingGPU.MemoryType = data.MemoryType
	existingGPU.MemorySize = ParseFloat(data.MemorySize)
	existingGPU.PowerConsumption = ParseFloat(data.PowerConsumption)
	existingGPU.InputInterface = data.InputInterface
	existingGPU.CoolingSystem = data.CoolingSystem
	existingGPU.OutputPorts = data.OutputPorts
	existingGPU.Monitors = ParseInt(data.Monitors)

	// Save the updated GPU in the database
	if err := database.DB.Model(&existingGPU).Updates(existingGPU).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update GPU",
			"error":   err.Error(),
		})
		return
	}

	// Save the updated Product in the database
	if err := database.DB.Model(&existingGPU.Product).Updates(existingGPU.Product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/")
}

func AdminDeleteGPUByID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid product ID",
		})
		return
	}

	var data models.Product
	result := database.DB.First(&data, "id = ?", productID)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   result.Error.Error(),
		})
		return
	}

	// Delete the GPU
	if err := database.DB.Where("product_id = ?", productID).Delete(&models.GPU{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete GPU",
			"error":   err.Error(),
		})
		return
	}

	deleteImage(data.Image)

	// Delete the Product
	if err := database.DB.Delete(&models.Product{}, productID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/")
}

// Function for CPU
func AdminAddCPU(c *gin.Context) {
	var data models.RequestCPU
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	cpu := models.CPU{
		Product: models.Product{
			ProductName: data.Product.ProductName,
			CategoryID:  ParseCategory(data.Product.Category),
			Country:     data.Product.Country,
			Description: data.Product.Description,
			Brand:       data.Product.Brand,
			Stock:       ParseUint(data.Product.Stock),
			Price:       ParseFloat(data.Product.Price),
			Image:       saveImage(data.Product.Image, data.Product.ProductName, "CPUs"),
		},

		Socket:           data.Socket,
		CoreCount:        uint(ParseUint(data.CoreCount)),
		ThreadCount:      uint(ParseUint(data.ThreadCount)),
		BaseClock:        ParseFloat(data.BaseClock),
		BoostClock:       ParseFloat(data.BoostClock),
		CacheSize:        ParseFloat(data.CacheSize),
		PowerConsumption: ParseFloat(data.PowerConsumption),
	}

	if err := database.DB.Create(&cpu).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to create CPU",
			"detail": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusMovedPermanently, "/admin/panel/products/CPUs/add_page")
}

func AdminEditCPUByID(c *gin.Context) {
	// Get the CPU ID from the URL parameter
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid CPU ID",
		})
		return
	}

	// Retrieve the existing CPU from the database
	var existingCPU models.CPU
	if err := database.DB.Preload("Product").First(&existingCPU, "product_id = ?", productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "CPU not found",
			"error":   err.Error(),
		})
		return
	}

	// Parse the request body to get the updated GPU data
	var data models.RequestCPU
	if err := c.ShouldBindJSON(&data); err != nil {
		fmt.Printf("%v", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid CPU data",
			"error":   err.Error(),
		})
		return
	}

	existingCPU.Product.ProductName = data.Product.ProductName
	existingCPU.Product.Country = data.Product.Country
	existingCPU.Product.Description = data.Product.Description
	existingCPU.Product.Brand = data.Product.Brand
	existingCPU.Product.Stock = ParseUint(data.Product.Stock)
	existingCPU.Product.Price = ParseFloat(data.Product.Price)

	existingCPU.Socket = data.Socket
	existingCPU.CoreCount = uint(ParseUint(data.CoreCount))
	existingCPU.ThreadCount = uint(ParseUint(data.ThreadCount))
	existingCPU.BaseClock = ParseFloat(data.BaseClock)
	existingCPU.BoostClock = ParseFloat(data.BoostClock)
	existingCPU.CacheSize = ParseFloat(data.CacheSize)
	existingCPU.PowerConsumption = ParseFloat(data.PowerConsumption)

	// Save the updated CPU in the database
	if err := database.DB.Model(&existingCPU).Updates(existingCPU).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update CPU",
			"error":   err.Error(),
		})
		return
	}

	// Save the updated Product in the database
	if err := database.DB.Model(&existingCPU.Product).Updates(existingCPU.Product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/")
}

func AdminDeleteCPUByID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid product ID",
		})
		return
	}

	var data models.Product
	result := database.DB.First(&data, "id = ?", productID)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   result.Error.Error(),
		})
		return
	}

	// Delete the GPU
	if err := database.DB.Where("product_id = ?", productID).Delete(&models.CPU{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete CPU",
			"error":   err.Error(),
		})
		return
	}

	deleteImage(data.Image)

	// Delete the Product
	if err := database.DB.Delete(&models.Product{}, productID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/")
}

// Function for RAM
func AdminAddRAM(c *gin.Context) {
	var data models.RequestRAM
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	ram := models.RAM{
		Product: models.Product{
			ProductName: data.Product.ProductName,
			CategoryID:  ParseCategory(data.Product.Category),
			Country:     data.Product.Country,
			Description: data.Product.Description,
			Brand:       data.Product.Brand,
			Stock:       ParseUint(data.Product.Stock),
			Price:       ParseFloat(data.Product.Price),
			Image:       saveImage(data.Product.Image, data.Product.ProductName, "RAMs"),
		},

		Capacity:     ParseFloat(data.Capacity),
		Speed:        ParseFloat(data.Speed),
		MemoryType:   data.MemoryType,
		CasLatency:   ParseFloat(data.CasLatency),
		Voltage:      ParseFloat(data.Voltage),
		HeatSpreader: data.HeatSpreader,
	}

	if err := database.DB.Create(&ram).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to create RAM",
			"detail": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusMovedPermanently, "/admin/panel/products/RAMs/add_page")
}

func AdminEditRAMByID(c *gin.Context) {
	// Get the RAM ID from the URL parameter
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid RAM ID",
		})
		return
	}

	// Retrieve the existing RAN from the database
	var existingRAM models.RAM
	if err := database.DB.Preload("Product").First(&existingRAM, "product_id = ?", productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "RAM not found",
			"error":   err.Error(),
		})
		return
	}

	// Parse the request body to get the updated GPU data
	var data models.RequestRAM
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid RAM data",
			"error":   err.Error(),
		})
		return
	}

	existingRAM.Product.ProductName = data.Product.ProductName
	existingRAM.Product.Country = data.Product.Country
	existingRAM.Product.Description = data.Product.Description
	existingRAM.Product.Brand = data.Product.Brand
	existingRAM.Product.Stock = ParseUint(data.Product.Stock)
	existingRAM.Product.Price = ParseFloat(data.Product.Price)

	existingRAM.Capacity = ParseFloat(data.Capacity)
	existingRAM.Speed = ParseFloat(data.Speed)
	existingRAM.MemoryType = data.MemoryType
	existingRAM.CasLatency = ParseFloat(data.CasLatency)
	existingRAM.Voltage = ParseFloat(data.Voltage)
	existingRAM.HeatSpreader = data.HeatSpreader

	// Save the updated RAM in the database
	if err := database.DB.Model(&existingRAM).Updates(existingRAM).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update RAM",
			"error":   err.Error(),
		})
		return
	}

	// Save the updated Product in the database
	if err := database.DB.Model(&existingRAM.Product).Updates(existingRAM.Product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/")
}

func AdminDeleteRAMByID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid product ID",
		})
		return
	}

	var data models.Product
	result := database.DB.First(&data, "id = ?", productID)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   result.Error.Error(),
		})
		return
	}

	// Delete the GPU
	if err := database.DB.Where("product_id = ?", productID).Delete(&models.RAM{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete RAM",
			"error":   err.Error(),
		})
		return
	}

	deleteImage(data.Image)

	// Delete the Product
	if err := database.DB.Delete(&models.Product{}, productID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/")
}

// Function for SSD

func AdminAddSSD(c *gin.Context) {
	var data models.RequestSSD
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	ssd := models.SSD{
		Product: models.Product{
			ProductName: data.Product.ProductName,
			CategoryID:  ParseCategory(data.Product.Category),
			Country:     data.Product.Country,
			Description: data.Product.Description,
			Brand:       data.Product.Brand,
			Stock:       ParseUint(data.Product.Stock),
			Price:       ParseFloat(data.Product.Price),
			Image:       saveImage(data.Product.Image, data.Product.ProductName, "SSDs"),
		},

		Capacity:       ParseFloat(data.Capacity),
		Endurance:      ParseFloat(data.Endurance),
		InputInterface: data.InputInterface,
		ReadSpeed:      ParseFloat(data.ReadSpeed),
		WriteSpeed:     ParseFloat(data.WriteSpeed),
		FormFactor:     data.FormFactor,
		Encryption:     data.Encryption,
	}

	if err := database.DB.Create(&ssd).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to create SSD",
			"detail": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusMovedPermanently, "/admin/panel/products/SSDs/add_page")
}

func AdminEditSSDByID(c *gin.Context) {
	// Get the SSD ID from the URL parameter
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid SSD ID",
		})
		return
	}

	// Retrieve the existing SSD from the database
	var existingSSD models.SSD
	if err := database.DB.Preload("Product").First(&existingSSD, "product_id = ?", productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "SSD not found",
			"error":   err.Error(),
		})
		return
	}

	// Parse the request body to get the updated GPU data
	var data models.RequestSSD
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid SSD data",
			"error":   err.Error(),
		})
		return
	}

	existingSSD.Product.ProductName = data.Product.ProductName
	existingSSD.Product.Country = data.Product.Country
	existingSSD.Product.Description = data.Product.Description
	existingSSD.Product.Brand = data.Product.Brand
	existingSSD.Product.Stock = ParseUint(data.Product.Stock)
	existingSSD.Product.Price = ParseFloat(data.Product.Price)

	existingSSD.Capacity = ParseFloat(data.Capacity)
	existingSSD.Endurance = ParseFloat(data.Endurance)
	existingSSD.Encryption = data.Encryption
	existingSSD.ReadSpeed = ParseFloat(data.ReadSpeed)
	existingSSD.WriteSpeed = ParseFloat(data.WriteSpeed)
	existingSSD.InputInterface = data.InputInterface
	existingSSD.FormFactor = data.FormFactor

	// Save the updated GPU in the database
	if err := database.DB.Model(&existingSSD).Updates(existingSSD).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update SSD",
			"error":   err.Error(),
		})
		return
	}

	// Save the updated Product in the database
	if err := database.DB.Model(&existingSSD.Product).Updates(existingSSD.Product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/")
}

func AdminDeleteSSDByID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid product ID",
		})
		return
	}

	var data models.Product
	result := database.DB.First(&data, "id = ?", productID)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   result.Error.Error(),
		})
		return
	}

	// Delete the SSD
	if err := database.DB.Where("product_id = ?", productID).Delete(&models.SSD{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete SSD",
			"error":   err.Error(),
		})
		return
	}

	deleteImage(data.Image)

	// Delete the Product
	if err := database.DB.Delete(&models.Product{}, productID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/")
}

// Function of HDD
func AdminAddHDD(c *gin.Context) {
	var data models.RequestHDD
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request data",
			"detail": err.Error(),
		})
		return
	}

	hdd := models.HDD{
		Product: models.Product{
			ProductName: data.Product.ProductName,
			CategoryID:  ParseCategory(data.Product.Category),
			Country:     data.Product.Country,
			Description: data.Product.Description,
			Brand:       data.Product.Brand,
			Stock:       ParseUint(data.Product.Stock),
			Price:       ParseFloat(data.Product.Price),
			Image:       saveImage(data.Product.Image, data.Product.ProductName, "HDDs"),
		},

		Capacity:         ParseFloat(data.Capacity),
		BufferSize:       ParseFloat(data.BufferSize),
		TransferRate:     ParseFloat(data.TransferRate),
		RotationSpeed:    ParseFloat(data.RotationSpeed),
		PowerConsumption: ParseFloat(data.PowerConsumption),
		InputInterface:   data.InputInterface,
		FormFactor:       data.FormFactor,
		SeekTime:         ParseFloat(data.SeekTime),
	}

	if err := database.DB.Create(&hdd).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Failed to create user",
			"detail": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusMovedPermanently, "/admin/panel/products/HDDs/add_page")
}

func AdminEditHDDByID(c *gin.Context) {
	// Get the GPU ID from the URL parameter
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid HDD ID",
		})
		return
	}

	// Retrieve the existing HDD from the database
	var existingHDD models.HDD
	if err := database.DB.Preload("Product").First(&existingHDD, "product_id = ?", productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "HDD not found",
			"error":   err.Error(),
		})
		return
	}

	// Parse the request body to get the updated GPU data
	var data models.RequestHDD
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid GPU data",
			"error":   err.Error(),
		})
		return
	}

	existingHDD.Product.ProductName = data.Product.ProductName
	existingHDD.Product.Country = data.Product.Country
	existingHDD.Product.Description = data.Product.Description
	existingHDD.Product.Brand = data.Product.Brand
	existingHDD.Product.Stock = ParseUint(data.Product.Stock)
	existingHDD.Product.Price = ParseFloat(data.Product.Price)

	existingHDD.Capacity = ParseFloat(data.Capacity)
	existingHDD.BufferSize = ParseFloat(data.BufferSize)
	existingHDD.FormFactor = data.FormFactor
	existingHDD.TransferRate = ParseFloat(data.TransferRate)
	existingHDD.PowerConsumption = ParseFloat(data.PowerConsumption)
	existingHDD.InputInterface = data.InputInterface
	existingHDD.SeekTime = ParseFloat(data.SeekTime)
	existingHDD.RotationSpeed = ParseFloat(data.RotationSpeed)

	// Save the updated HDD in the database
	if err := database.DB.Model(&existingHDD).Updates(existingHDD).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update HDD",
			"error":   err.Error(),
		})
		return
	}

	// Save the updated Product in the database
	if err := database.DB.Model(&existingHDD.Product).Updates(existingHDD.Product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/")
}

func AdminDeleteHDDByID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid product ID",
		})
		return
	}

	var data models.Product
	result := database.DB.First(&data, "id = ?", productID)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   result.Error.Error(),
		})
		return
	}

	// Delete the HDD
	if err := database.DB.Where("product_id = ?", productID).Delete(&models.HDD{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete HDD",
			"error":   err.Error(),
		})
		return
	}

	deleteImage(data.Image)

	// Delete the Product
	if err := database.DB.Delete(&models.Product{}, productID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete Product",
			"error":   err.Error(),
		})
		return
	}

	c.Redirect(http.StatusPermanentRedirect, "/")
}
