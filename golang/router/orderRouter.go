package router

import (
	"github.com/akgupta-47/go-service/controller"
	"github.com/akgupta-47/go-service/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

func OrderRoutes(app *fiber.App) {
	// Middleware goes on the group, so only /orders and /ws need a login.
	orders := app.Group("/orders", middleware.Authenticate)

	customer := middleware.RequireRole("USER", "ADMIN")
	shop := middleware.RequireRole("VENDOR")

	orders.Post("/", customer, controller.CreateOrder)
	orders.Get("/user", controller.GetOrdersUser)
	orders.Get("/open", shop, controller.GetOpenOrders)
	orders.Get("/shop", shop, controller.GetOrdersShop)
	orders.Get("/:order_id", controller.GetOrderById)
	orders.Post("/:order_id/cancel", controller.CancelOrder)
	orders.Post("/:order_id/bids", shop, controller.PlaceBid)
	orders.Post("/:order_id/bids/:bid_id/accept", controller.AcceptBid)
	orders.Post("/:order_id/checkout", controller.Checkout)
	orders.Post("/:order_id/payment/confirm", controller.ConfirmPayment)

	ws := app.Group("/ws", func(c *fiber.Ctx) error {
		if !websocket.IsWebSocketUpgrade(c) {
			return fiber.ErrUpgradeRequired
		}
		return c.Next()
	}, middleware.Authenticate)

	ws.Get("/shops", shop, websocket.New(controller.ShopFeed))
	ws.Get("/orders/:order_id", websocket.New(controller.OrderFeed))
}
