package models

import (
	"time"

	utils "github.com/akgupta-47/go-service/utils/generic"
	"gorm.io/gorm"
)

// OrderItem is a snapshot of a cart line at checkout (composite key OrderID + ProductID).
// Name and price are copied so the order does not change if the catalogue does.
type OrderItem struct {
	OrderID     utils.ShortUUID `gorm:"type:varchar(22);not null;primaryKey" json:"order_id"`
	ProductID   string          `gorm:"type:varchar(64);not null;primaryKey" json:"product_id" validate:"required"`
	ProductName string          `gorm:"type:varchar(255);not null" json:"product_name"`
	Price       float64         `gorm:"not null" json:"price"`
	Quantity    int32           `gorm:"not null;check:quantity > 0" json:"quantity" validate:"required,gt=0"`
	Available   bool            `gorm:"default:true" json:"available"`
	CreatedAt   time.Time       `json:"created_at"`
}

// BeforeCreate Hook to Ensure OrderID & ProductID Are Set
func (oi *OrderItem) BeforeCreate(tx *gorm.DB) error {
	if oi.OrderID == "" || oi.ProductID == "" {
		return gorm.ErrMissingWhereClause // Prevent saving if OrderID or ProductID is empty
	}
	return nil
}
