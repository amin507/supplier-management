package models

import (
	"time"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Supplier struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primary_key"`
	Name         string    `gorm:"size:255;not null"`
	NickName     string    `gorm:"size:100"`
	SupplierCode string    `gorm:"size:50;uniqueIndex"`
	Status       string    `gorm:"size:50;default:'draft'"`
	Addresses    []SupplierAddress
	Contacts     []SupplierContact
	Workflows    []SupplierWorkflow
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type SupplierAddress struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primary_key"`
	SupplierID  uuid.UUID `gorm:"type:uuid;not null"`
	AddressType string    `gorm:"size:50"`
	Address     string
	IsMain      bool `gorm:"default:false"`
	CreatedAt   time.Time
}

type SupplierContact struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primary_key"`
	SupplierID  uuid.UUID `gorm:"type:uuid;not null"`
	Name        string    `gorm:"size:255"`
	JobPosition string    `gorm:"size:100"`
	Email       string    `gorm:"size:255"`
	Phone       string    `gorm:"size:50"`
	Mobile      string    `gorm:"size:50"`
	IsMain      bool      `gorm:"default:false"`
	CreatedAt   time.Time
}

type WorkflowStage struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primary_key"`
	Name       string    `gorm:"size:100;not null"`
	SLAHours   int
	StageOrder int
}

type SupplierWorkflow struct {
	ID            uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primary_key"`
	SupplierID    uuid.UUID `gorm:"type:uuid;not null"`
	CurrentStageID uuid.UUID `gorm:"type:uuid;not null"`
	CurrentStage  WorkflowStage `gorm:"foreignKey:CurrentStageID"`
	Status        string    `gorm:"size:50;default:'pending'"`
	AssignedTo    string    `gorm:"size:255"`
	Notes         string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type BlockRequest struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primary_key"`
	SupplierID uuid.UUID `gorm:"type:uuid;not null"`
	Supplier   Supplier  `gorm:"foreignKey:SupplierID"`
	Reason     string
	Status     string `gorm:"size:50;default:'pending'"`
	CreatedBy  string `gorm:"size:255"`
	CreatedAt  time.Time
}