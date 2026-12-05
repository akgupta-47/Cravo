package models

import (
	"time"

	utils "github.com/akgupta-47/go-service/utils/generic"
	"gorm.io/gorm"
)

const (
	BidOpen     = "OPEN"
	BidAccepted = "ACCEPTED"
	BidRejected = "REJECTED"
)

// Bid is a shop's offer to fulfil an order: a price for the whole basket and
// how long delivery will take. While the order is BIDDING, bids live in Redis
// (one per shop, a re-bid replaces the old one). When the customer accepts
// one, every bid is moved to Postgres with its final status.
type Bid struct {
	ID         utils.ShortUUID `gorm:"type:varchar(22);primaryKey" json:"id"`
	OrderID    utils.ShortUUID `gorm:"type:varchar(22);not null;index" json:"order_id"`
	ShopID     string          `gorm:"type:varchar(64);not null;index" json:"shop_id"`
	ShopName   string          `gorm:"type:varchar(255)" json:"shop_name"`
	Amount     float64         `gorm:"not null" json:"amount" validate:"required,gt=0"`
	EtaMinutes int             `gorm:"not null" json:"eta_minutes" validate:"required,gt=0,lte=240"`
	Distance   float64         `gorm:"not null;default:0" json:"distance" validate:"gte=0"`
	Status     string          `gorm:"type:varchar(16);not null;default:'OPEN'" json:"status"`
	CreatedAt  time.Time       `json:"created_at"`
}

func (b *Bid) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == "" { // Ensure ID is not empty
		b.ID = utils.NewShortUUID() // Generate a new ShortUUID
	}
	return nil
}

// PlaceBidRequest is what a shop sends.
type PlaceBidRequest struct {
	Amount     float64 `json:"amount" validate:"required,gt=0"`
	EtaMinutes int     `json:"eta_minutes" validate:"required,gt=0,lte=240"`
	Distance   float64 `json:"distance" validate:"gte=0"`
}

// CreateOrderRequest is what the customer sends at checkout; the items come from their cart.
type CreateOrderRequest struct {
	ProfileID string `json:"profile_id"`
	Address   string `json:"address" validate:"required,min=5"`
}
