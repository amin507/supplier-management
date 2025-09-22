package main

import (
	"log"
	"supplier-management/internal/config"
	"supplier-management/internal/database"
	"supplier-management/internal/handlers"
	"supplier-management/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	
	cfg := config.LoadConfig()

	
	db, err := database.ConnectDB(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	
	db.AutoMigrate(
		&models.Supplier{},
		&models.SupplierAddress{},
		&models.SupplierContact{},
		&models.WorkflowStage{},
		&models.SupplierWorkflow{},
		&models.BlockRequest{},
	)

	
	supplierHandler := &handlers.SupplierHandler{DB: db}
	workflowHandler := &handlers.WorkflowHandler{DB: db}

	
	router := gin.Default()

	
	supplierGroup := router.Group("/api/suppliers")
	{
		supplierGroup.GET("", supplierHandler.GetSuppliers)
		supplierGroup.POST("", supplierHandler.CreateSupplier)
		supplierGroup.GET("/:id", supplierHandler.GetSupplierByID)
		supplierGroup.POST("/:id/submit-review", workflowHandler.SubmitForReview)
	}

	
	log.Printf("Server starting on port %s", cfg.Port)
	router.Run(":" + cfg.Port)
}