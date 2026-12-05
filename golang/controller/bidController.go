package controller

import (
	"errors"

	"github.com/akgupta-47/go-service/events"
	"github.com/akgupta-47/go-service/middleware"
	models "github.com/akgupta-47/go-service/model"
	helper "github.com/akgupta-47/go-service/utils/appUtils"
	"github.com/gofiber/fiber/v2"
)

// PlaceBid lets a shop offer a price and ETA for an open order. Re-bidding
// replaces the shop's previous bid.
// POST /orders/:order_id/bids  {amount, eta_minutes, distance}
func PlaceBid(c *fiber.Ctx) error {
	var req models.PlaceBidRequest
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := validate.Struct(req); err != nil {
		return fail(c, fiber.StatusBadRequest, "amount and eta_minutes (1-240) are required")
	}

	order, err := loadOrder(c)
	if order == nil {
		return err
	}
	if err := helper.ValidateBid(order, req.Amount); err != nil {
		return fail(c, fiber.StatusConflict, err.Error())
	}

	shopName, _ := c.Locals(middleware.LocalName).(string)
	bid := &models.Bid{
		OrderID:    order.ID,
		ShopID:     middleware.UID(c),
		ShopName:   shopName,
		Amount:     helper.Round2(req.Amount),
		EtaMinutes: req.EtaMinutes,
		Distance:   req.Distance,
	}
	if err := helper.StoreBidAndPublish(bid); err != nil {
		return fail(c, fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(bid)
}

// AcceptBid is the customer choosing a shop.
// POST /orders/:order_id/bids/:bid_id/accept
func AcceptBid(c *fiber.Ctx) error {
	order, err := loadOrder(c)
	if order == nil {
		return err
	}
	if order.UserID != middleware.UID(c) {
		return fail(c, fiber.StatusNotFound, "order not found")
	}

	updated, err := helper.AcceptBid(order, c.Params("bid_id"))
	if err != nil {
		if errors.Is(err, helper.ErrNotBidding) || errors.Is(err, helper.ErrBidTooHigh) {
			return fail(c, fiber.StatusConflict, err.Error())
		}
		return fail(c, fiber.StatusBadRequest, err.Error())
	}

	helper.AnnounceStatus(updated)
	shopID := ""
	if updated.ShopID != nil {
		shopID = *updated.ShopID
	}
	events.Publish(events.OrderEvent{Type: "order.accepted", OrderID: string(updated.ID), UserID: updated.UserID, ShopID: shopID, Total: updated.Total})

	return c.JSON(updated)
}
