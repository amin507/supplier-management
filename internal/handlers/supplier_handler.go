package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"supplier-management/internal/models"
	"gorm.io/gorm"
)

type SupplierHandler struct {
	DB *gorm.DB
}

type CreateSupplierRequest struct {
	Name     string `json:"name" binding:"required"`
	NickName string `json:"nick_name"`
}


func (h *SupplierHandler) GetSuppliers(c *gin.Context) {
	var suppliers []models.Supplier
	result := h.DB.Preload("Addresses").Preload("Contacts").Find(&suppliers)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": suppliers,
		"meta": gin.H{
			"total": len(suppliers),
		},
	})
}


func (h *SupplierHandler) CreateSupplier(c *gin.Context) {
	var input CreateSupplierRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	supplier := models.Supplier{
		Name:     input.Name,
		NickName: input.NickName,
		Status:   "draft",
	}

	result := h.DB.Create(&supplier)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Supplier created successfully",
		"data":    supplier,
	})
}


func (h *SupplierHandler) GetSupplierByID(c *gin.Context) {
	id := c.Param("id")
	
	var supplier models.Supplier
	result := h.DB.Preload("Addresses").Preload("Contacts").First(&supplier, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Supplier not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": supplier})
}