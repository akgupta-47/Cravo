package controller

import (
	"errors"
	"log"

	"github.com/akgupta-47/go-service/clients"
	database "github.com/akgupta-47/go-service/db"
	"github.com/akgupta-47/go-service/events"
	"github.com/akgupta-47/go-service/middleware"
	models "github.com/akgupta-47/go-service/model"
	helper "github.com/akgupta-47/go-service/utils/appUtils"
	utils "github.com/akgupta-47/go-service/utils/generic"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

var validate = validator.New()

func fail(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{"error": msg})
}

// loadOrder fetches an order with its items, or writes a 404.
func loadOrder(c *fiber.Ctx) (*models.Order, error) {
	var order models.Order
	err := database.DB.Preload("Items").First(&order, "id = ?", c.Params("order_id")).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fail(c, fiber.StatusNotFound, "order not found")
	}
	if err != nil {
		return nil, fail(c, fiber.StatusInternalServerError, "failed to retrieve order")
	}
	return &order, nil
}

// canView: the customer, the shop that won it, any shop while it is still
// open for bids, and admins.
func canView(c *fiber.Ctx, o *models.Order) bool {
	uid, ut := middleware.UID(c), middleware.UserType(c)
	switch {
	case ut == "ADMIN" || o.UserID == uid:
		return true
	case ut == "VENDOR" && o.Status == models.StatusBidding:
		return true
	case ut == "VENDOR" && o.ShopID != nil && *o.ShopID == uid:
		return true
	}
	return false
}

// CreateOrder turns the customer's cart into an order that is open for bids.
// POST /orders  {address, profile_id}
func CreateOrder(c *fiber.Ctx) error {
	var req models.CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := validate.Struct(req); err != nil {
		return fail(c, fiber.StatusBadRequest, "a delivery address is required")
	}

	token, _ := c.Locals(middleware.LocalToken).(string)
	cart, err := clients.FetchCart(token)
	if err != nil {
		log.Printf("create order: %v", err)
		return fail(c, fiber.StatusBadGateway, "could not load your cart")
	}
	if len(cart.Items) == 0 {
		return fail(c, fiber.StatusBadRequest, helper.ErrNothingToOrder.Error())
	}

	order := models.Order{
		ID:          utils.NewShortUUID(),
		UserID:      middleware.UID(c),
		Status:      models.StatusBidding,
		ProfileID:   req.ProfileID,
		Address:     req.Address,
		Subtotal:    cart.Fee.Total,
		PlatformFee: cart.Fee.PlatformFee,
		Delivery:    cart.Fee.Delivery,
		Tax:         cart.Fee.Tax,
		Discount:    cart.Fee.Discount,
		Total:       cart.Fee.Final,
	}
	for _, it := range cart.Items {
		order.Items = append(order.Items, models.OrderItem{
			OrderID:     order.ID,
			ProductID:   it.ProductID,
			ProductName: it.ProductName,
			Price:       it.Price,
			Quantity:    it.Quantity,
			Available:   true,
		})
	}

	// GORM inserts the order and its items in one transaction.
	if err := database.DB.Create(&order).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create order", "message": err.Error()})
	}

	if err := clients.ClearCart(token); err != nil {
		log.Printf("order %s created but cart not cleared: %v", order.ID, err)
	}

	helper.AnnounceOpenOrder(&order)
	events.Publish(events.OrderEvent{Type: "order.created", OrderID: string(order.ID), UserID: order.UserID, Total: order.Total})

	return c.Status(fiber.StatusCreated).JSON(order)
}

// GetOrdersUser lists the customer's orders, newest first.
// GET /orders/user
func GetOrdersUser(c *fiber.Ctx) error {
	var orders []models.Order
	if err := database.DB.Preload("Items").
		Where("user_id = ?", middleware.UID(c)).
		Order("created_at desc").Find(&orders).Error; err != nil {
		return fail(c, fiber.StatusInternalServerError, "failed to retrieve orders")
	}
	return c.JSON(orders)
}

// GetOpenOrders lists orders still taking bids, for shops.
// GET /orders/open
func GetOpenOrders(c *fiber.Ctx) error {
	var orders []models.Order
	if err := database.DB.Preload("Items").
		Where("status = ?", models.StatusBidding).
		Order("created_at desc").Limit(50).Find(&orders).Error; err != nil {
		return fail(c, fiber.StatusInternalServerError, "failed to retrieve orders")
	}
	return c.JSON(orders)
}

// GetOrdersShop lists the orders a shop has won.
// GET /orders/shop
func GetOrdersShop(c *fiber.Ctx) error {
	var orders []models.Order
	if err := database.DB.Preload("Items").
		Where("shop_id = ?", middleware.UID(c)).
		Order("created_at desc").Find(&orders).Error; err != nil {
		return fail(c, fiber.StatusInternalServerError, "failed to retrieve orders")
	}
	return c.JSON(orders)
}

// GetOrderById returns one order plus its bids.
// GET /orders/:order_id
func GetOrderById(c *fiber.Ctx) error {
	order, err := loadOrder(c)
	if order == nil {
		return err
	}
	if !canView(c, order) {
		return fail(c, fiber.StatusNotFound, "order not found")
	}

	bids, err := helper.ListBids(order)
	if err != nil {
		return fail(c, fiber.StatusInternalServerError, "failed to load bids")
	}
	// shops only see their own bid, the customer sees all of them
	if middleware.UserType(c) == "VENDOR" {
		mine := []models.Bid{}
		for _, b := range bids {
			if b.ShopID == middleware.UID(c) {
				mine = append(mine, b)
			}
		}
		bids = mine
	}
	return c.JSON(fiber.Map{"order": order, "bids": bids})
}

// CancelOrder lets the customer cancel before paying.
// POST /orders/:order_id/cancel
func CancelOrder(c *fiber.Ctx) error {
	order, err := loadOrder(c)
	if order == nil {
		return err
	}
	if order.UserID != middleware.UID(c) {
		return fail(c, fiber.StatusNotFound, "order not found")
	}
	if !helper.CanTransition(order.Status, models.StatusCancelled) {
		return fail(c, fiber.StatusConflict, helper.ErrBadTransition.Error())
	}

	res := database.DB.Model(&models.Order{}).
		Where("id = ? AND status = ?", order.ID, order.Status).
		Update("status", models.StatusCancelled)
	if res.Error != nil || res.RowsAffected == 0 {
		return fail(c, fiber.StatusConflict, "order changed, try again")
	}
	order.Status = models.StatusCancelled

	helper.AnnounceStatus(order)
	events.Publish(events.OrderEvent{Type: "order.cancelled", OrderID: string(order.ID), UserID: order.UserID})
	return c.JSON(order)
}
