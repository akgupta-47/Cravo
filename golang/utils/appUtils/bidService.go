package helper

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	database "github.com/akgupta-47/go-service/db"
	models "github.com/akgupta-47/go-service/model"
	utils "github.com/akgupta-47/go-service/utils/generic"
	"gorm.io/gorm"
)

// Redis layout
//
//	bids:<orderID>     hash, field = shopID, value = bid JSON (one live bid per shop)
//	orders:open        pub/sub channel every VENDOR socket listens to
//	order:<orderID>    pub/sub channel the customer's socket listens to
const (
	OpenOrdersChannel = "orders:open"
	bidTTL            = 2 * time.Hour
)

func bidsKey(orderID utils.ShortUUID) string { return fmt.Sprintf("bids:%s", orderID) }

// OrderChannel is the pub/sub channel for one order's live updates.
func OrderChannel(orderID utils.ShortUUID) string { return fmt.Sprintf("order:%s", orderID) }

// Event is what goes over the websockets.
type Event struct {
	Type  string        `json:"type"` // order.open | order.closed | bid | status
	Order *models.Order `json:"order,omitempty"`
	Bid   *models.Bid   `json:"bid,omitempty"`
}

func publish(channel string, evt Event) {
	body, err := json.Marshal(evt)
	if err != nil {
		return
	}
	database.RedisClient.Publish(database.Ctx, channel, body)
}

// AnnounceOpenOrder tells every connected shop that an order wants bids.
func AnnounceOpenOrder(order *models.Order) {
	publish(OpenOrdersChannel, Event{Type: "order.open", Order: order})
}

// AnnounceStatus tells the customer (and shops, if bidding closed) about a status change.
func AnnounceStatus(order *models.Order) {
	publish(OrderChannel(order.ID), Event{Type: "status", Order: order})
	if order.Status != models.StatusBidding {
		publish(OpenOrdersChannel, Event{Type: "order.closed", Order: &models.Order{ID: order.ID, Status: order.Status}})
	}
}

// StoreBidAndPublish stores (or replaces) a shop's bid and pushes it to the customer live.
func StoreBidAndPublish(bid *models.Bid) error {
	if bid.ID == "" {
		bid.ID = utils.NewShortUUID()
	}
	bid.Status = models.BidOpen
	bid.CreatedAt = time.Now().UTC()

	bidJSON, err := json.Marshal(bid)
	if err != nil {
		return fmt.Errorf("failed to marshal bid: %w", err)
	}

	key := bidsKey(bid.OrderID)
	if err := database.RedisClient.HSet(database.Ctx, key, bid.ShopID, bidJSON).Err(); err != nil {
		return fmt.Errorf("failed to store bid in Redis: %w", err)
	}
	database.RedisClient.Expire(database.Ctx, key, bidTTL)

	publish(OrderChannel(bid.OrderID), Event{Type: "bid", Bid: bid})
	return nil
}

// ListBids returns live bids from Redis while bidding, or the stored ones after.
func ListBids(order *models.Order) ([]models.Bid, error) {
	if order.Status != models.StatusBidding {
		var bids []models.Bid
		err := database.DB.Where("order_id = ?", order.ID).Order("amount asc").Find(&bids).Error
		return bids, err
	}

	raw, err := database.RedisClient.HGetAll(database.Ctx, bidsKey(order.ID)).Result()
	if err != nil {
		return nil, err
	}
	bids := make([]models.Bid, 0, len(raw))
	for _, v := range raw {
		var b models.Bid
		if err := json.Unmarshal([]byte(v), &b); err == nil {
			bids = append(bids, b)
		}
	}
	// cheapest first, then fastest
	sort.Slice(bids, func(i, j int) bool {
		if bids[i].Amount != bids[j].Amount {
			return bids[i].Amount < bids[j].Amount
		}
		return bids[i].EtaMinutes < bids[j].EtaMinutes
	})
	return bids, nil
}

// AcceptBid locks in one bid: the order gets the shop, ETA and new total, and every
// bid is written to Postgres as ACCEPTED or REJECTED. Guarded on status, so two
// accepts racing each other cannot both win.
func AcceptBid(order *models.Order, bidID string) (*models.Order, error) {
	bids, err := ListBids(order)
	if err != nil {
		return nil, err
	}

	var chosen *models.Bid
	for i := range bids {
		if string(bids[i].ID) == bidID {
			chosen = &bids[i]
		}
	}
	if chosen == nil {
		return nil, fmt.Errorf("bid %s not found for this order", bidID)
	}
	if err := ValidateBid(order, chosen.Amount); err != nil {
		return nil, err
	}

	discount, tax, total := ApplyBid(order, chosen.Amount)

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Order{}).
			Where("id = ? AND status = ?", order.ID, models.StatusBidding).
			Updates(map[string]interface{}{
				"status":      models.StatusAccepted,
				"shop_id":     chosen.ShopID,
				"shop_name":   chosen.ShopName,
				"bid_id":      string(chosen.ID),
				"bid_amount":  chosen.Amount,
				"eta_minutes": chosen.EtaMinutes,
				"discount":    discount,
				"tax":         tax,
				"total":       total,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotBidding
		}

		for i := range bids {
			if bids[i].ID == chosen.ID {
				bids[i].Status = models.BidAccepted
			} else {
				bids[i].Status = models.BidRejected
			}
			if err := tx.Create(&bids[i]).Error; err != nil {
				return fmt.Errorf("failed to insert bid into PostgreSQL: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	database.RedisClient.Del(database.Ctx, bidsKey(order.ID))

	var updated models.Order
	if err := database.DB.Preload("Items").First(&updated, "id = ?", order.ID).Error; err != nil {
		return nil, err
	}
	return &updated, nil
}
