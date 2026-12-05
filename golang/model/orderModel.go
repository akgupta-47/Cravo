package models

import (
	"time"

	utils "github.com/akgupta-47/go-service/utils/generic"
	"gorm.io/gorm"
)

// Order lifecycle (owned by this service):
//
//	BIDDING  -> shops near the customer send bids over the websocket feed
//	ACCEPTED -> the customer picked a bid; the total is now fixed, waiting for payment
//	PAID     -> payment confirmed; `order.paid` goes to Kafka and the catalog
//	            service opens a delivery track
//	CANCELLED
const (
	StatusBidding   = "BIDDING"
	StatusAccepted  = "ACCEPTED"
	StatusPaid      = "PAID"
	StatusCancelled = "CANCELLED"
)

type Order struct {
	ID          utils.ShortUUID `gorm:"type:varchar(22);primaryKey" json:"id"`
	UserID      string          `gorm:"type:varchar(64);not null;index" json:"user_id"`
	Status      string          `gorm:"type:varchar(16);not null;index" json:"status"`
	ShopID      *string         `gorm:"type:varchar(64);index" json:"shop_id,omitempty"`
	ShopName    *string         `gorm:"type:varchar(255)" json:"shop_name,omitempty"`
	ProfileID   string          `gorm:"type:varchar(64)" json:"profile_id"`
	Address     string          `gorm:"type:text;not null" json:"address"`
	Subtotal    float64         `gorm:"not null" json:"subtotal"`
	PlatformFee float64         `gorm:"not null;default:0" json:"platform_fee"`
	Delivery    float64         `gorm:"not null;default:0" json:"delivery"`
	Tax         float64         `gorm:"not null;default:0" json:"tax"`
	Discount    float64         `gorm:"not null;default:0" json:"discount"`
	Total       float64         `gorm:"not null;check:total >= 0" json:"total"`
	BidID       *string         `gorm:"type:varchar(22)" json:"bid_id,omitempty"`
	BidAmount   *float64        `json:"bid_amount,omitempty"`
	EtaMinutes  *int            `json:"eta_minutes,omitempty"`
	PaymentMode string          `gorm:"type:varchar(16)" json:"payment_mode,omitempty"`
	PaymentID   *string         `gorm:"type:varchar(255)" json:"payment_id,omitempty"`
	FeedbackID  *string         `gorm:"type:varchar(22)" json:"feedback_id,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	Items       []OrderItem     `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items"`
}

// BeforeCreate Hook to Ensure ID is Set
func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID == "" {
		o.ID = utils.NewShortUUID()
	}
	return nil
}
