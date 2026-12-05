package controller

import (
	"encoding/json"
	"log"

	database "github.com/akgupta-47/go-service/db"
	"github.com/akgupta-47/go-service/middleware"
	models "github.com/akgupta-47/go-service/model"
	helper "github.com/akgupta-47/go-service/utils/appUtils"
	utils "github.com/akgupta-47/go-service/utils/generic"
	"github.com/gofiber/websocket/v2"
)

// pump forwards Redis pub/sub messages on one channel to a websocket until
// either side goes away. filter can drop messages (return false).
func pump(c *websocket.Conn, channel string, filter func([]byte) bool) {
	pubsub := database.RedisClient.Subscribe(database.Ctx, channel)
	defer pubsub.Close()

	// reader: the browser never sends anything useful, but reading is how
	// we notice it closed
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		for {
			if _, _, err := c.ReadMessage(); err != nil {
				return
			}
		}
	}()

	ch := pubsub.Channel()
	for {
		select {
		case <-closed:
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			if filter != nil && !filter([]byte(msg.Payload)) {
				continue
			}
			if err := c.WriteMessage(websocket.TextMessage, []byte(msg.Payload)); err != nil {
				log.Println("Error sending WebSocket message:", err)
				return
			}
		}
	}
}

// ShopFeed streams newly opened orders (and closed ones) to shops.
// GET /ws/shops
func ShopFeed(c *websocket.Conn) {
	pump(c, helper.OpenOrdersChannel, nil)
}

// OrderFeed streams bids and status changes for one order to its customer.
// GET /ws/orders/:order_id
func OrderFeed(c *websocket.Conn) {
	orderID := utils.ShortUUID(c.Params("order_id"))
	uid, _ := c.Locals(middleware.LocalUID).(string)
	userType, _ := c.Locals(middleware.LocalUserType).(string)

	var order models.Order
	if err := database.DB.First(&order, "id = ?", orderID).Error; err != nil {
		_ = c.WriteJSON(map[string]string{"type": "error", "error": "order not found"})
		return
	}

	isOwner := order.UserID == uid || userType == "ADMIN"
	isShop := userType == "VENDOR"
	if !isOwner && !isShop {
		_ = c.WriteJSON(map[string]string{"type": "error", "error": "order not found"})
		return
	}

	// shops watching an order only get status updates and their own bids
	var filter func([]byte) bool
	if !isOwner {
		filter = func(payload []byte) bool {
			var evt helper.Event
			if json.Unmarshal(payload, &evt) != nil {
				return false
			}
			return evt.Type == "status" || (evt.Bid != nil && evt.Bid.ShopID == uid)
		}
	}
	pump(c, helper.OrderChannel(orderID), filter)
}
