package controller

import (
	"fmt"
	"log"
	"os"

	database "github.com/akgupta-47/go-service/db"
	"github.com/akgupta-47/go-service/events"
	"github.com/akgupta-47/go-service/middleware"
	models "github.com/akgupta-47/go-service/model"
	helper "github.com/akgupta-47/go-service/utils/appUtils"
	"github.com/gofiber/fiber/v2"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/checkout/session"
)

// Payments
//
// With STRIPE_SECRET_KEY set (a test key, sk_test_...), checkout creates a
// Stripe Checkout session for the order total and the customer pays on
// Stripe's page. Stripe redirects back to the client with ?session_id=...,
// and the client calls /payment/confirm, which asks Stripe whether that
// session is paid. That avoids needing a public webhook URL for local dev.
//
// Without a key the service runs in "mock" mode: checkout returns a URL
// straight back to the client and confirm marks the order paid, so the
// whole flow can be tried with no Stripe account.

func stripeEnabled() bool { return os.Getenv("STRIPE_SECRET_KEY") != "" }

func clientURL() string {
	if u := os.Getenv("CLIENT_URL"); u != "" {
		return u
	}
	return "http://localhost:3000"
}

// Checkout starts payment for an ACCEPTED order.
// POST /orders/:order_id/checkout
func Checkout(c *fiber.Ctx) error {
	order, err := loadOrder(c)
	if order == nil {
		return err
	}
	if order.UserID != middleware.UID(c) {
		return fail(c, fiber.StatusNotFound, "order not found")
	}
	if order.Status != models.StatusAccepted {
		return fail(c, fiber.StatusConflict, "accept a bid before paying")
	}

	returnURL := fmt.Sprintf("%s/orders/%s", clientURL(), order.ID)

	if !stripeEnabled() {
		return c.JSON(fiber.Map{
			"mode":         "mock",
			"checkout_url": returnURL + "?session_id=mock_" + string(order.ID),
		})
	}

	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
	shopName := "your shop"
	if order.ShopName != nil && *order.ShopName != "" {
		shopName = *order.ShopName
	}

	params := &stripe.CheckoutSessionParams{
		Mode:              stripe.String(string(stripe.CheckoutSessionModePayment)),
		ClientReferenceID: stripe.String(string(order.ID)),
		SuccessURL:        stripe.String(returnURL + "?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:         stripe.String(returnURL + "?cancelled=1"),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency: stripe.String("inr"),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String(fmt.Sprintf("Cravo order %s from %s (%d items)", order.ID, shopName, len(order.Items))),
					},
					// the accepted bid plus delivery, tax and platform fee
					UnitAmount: stripe.Int64(helper.ToPaise(order.Total)),
				},
				Quantity: stripe.Int64(1),
			},
		},
	}
	params.AddMetadata("order_id", string(order.ID))

	s, err := session.New(params)
	if err != nil {
		log.Printf("session.New: %v", err)
		return fail(c, fiber.StatusBadGateway, "could not start payment: "+err.Error())
	}

	database.DB.Model(&models.Order{}).Where("id = ?", order.ID).
		Updates(map[string]interface{}{"payment_mode": "stripe", "payment_id": s.ID})

	return c.JSON(fiber.Map{"mode": "stripe", "checkout_url": s.URL})
}

// ConfirmPayment marks the order PAID once the payment is verified.
// POST /orders/:order_id/payment/confirm  {session_id}
func ConfirmPayment(c *fiber.Ctx) error {
	var body struct {
		SessionID string `json:"session_id"`
	}
	if err := c.BodyParser(&body); err != nil || body.SessionID == "" {
		return fail(c, fiber.StatusBadRequest, "session_id is required")
	}

	order, err := loadOrder(c)
	if order == nil {
		return err
	}
	if order.UserID != middleware.UID(c) {
		return fail(c, fiber.StatusNotFound, "order not found")
	}
	if order.Status == models.StatusPaid {
		return c.JSON(order) // idempotent: page refreshes call this again
	}
	if order.Status != models.StatusAccepted {
		return fail(c, fiber.StatusConflict, "order is not awaiting payment")
	}

	mode := "mock"
	if stripeEnabled() {
		mode = "stripe"
		stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
		s, err := session.Get(body.SessionID, nil)
		if err != nil {
			return fail(c, fiber.StatusBadGateway, "could not verify payment")
		}
		if s.ClientReferenceID != string(order.ID) || s.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid {
			return fail(c, fiber.StatusPaymentRequired, "payment not completed")
		}
	} else if body.SessionID != "mock_"+string(order.ID) {
		return fail(c, fiber.StatusBadRequest, "unknown payment session")
	}

	res := database.DB.Model(&models.Order{}).
		Where("id = ? AND status = ?", order.ID, models.StatusAccepted).
		Updates(map[string]interface{}{
			"status":       models.StatusPaid,
			"payment_mode": mode,
			"payment_id":   body.SessionID,
		})
	if res.Error != nil {
		return fail(c, fiber.StatusInternalServerError, "failed to record payment")
	}

	order.Status = models.StatusPaid
	order.PaymentMode = mode
	order.PaymentID = &body.SessionID

	helper.AnnounceStatus(order)
	evt := events.OrderEvent{Type: "order.paid", OrderID: string(order.ID), UserID: order.UserID, ProfileID: order.ProfileID, Total: order.Total}
	if order.ShopID != nil {
		evt.ShopID = *order.ShopID
	}
	if order.EtaMinutes != nil {
		evt.EtaMinutes = *order.EtaMinutes
	}
	events.Publish(evt)

	return c.JSON(order)
}
