package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"supplier-management/internal/models"
)

type WorkflowHandler struct {
	DB *gorm.DB
}


func (h *WorkflowHandler) SubmitForReview(c *gin.Context) {
	supplierID := c.Param("id")
	
	var supplier models.Supplier
	if err := h.DB.First(&supplier, "id = ?", supplierID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Supplier not found"})
		return
	}

	
	workflow := models.SupplierWorkflow{
		SupplierID:    supplier.ID,
		CurrentStageID: getStageIDByName(h.DB, "review"), // You need to implement this
		Status:        "pending",
		AssignedTo:    "procurement_team",
	}

	h.DB.Create(&workflow)
	
	
	h.DB.Model(&supplier).Update("status", "in_review")

	c.JSON(http.StatusOK, gin.H{
		"message": "Supplier submitted for review",
		"data":    workflow,
	})
}