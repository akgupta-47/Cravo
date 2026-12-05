package helper

import (
	"errors"
	"math"

	models "github.com/akgupta-47/go-service/model"
)

// Pure business rules, kept free of Redis/Postgres so they are easy to test.

var (
	ErrNotBidding     = errors.New("order is no longer taking bids")
	ErrBidTooHigh     = errors.New("bid cannot be higher than the catalogue price of the basket")
	ErrBadTransition  = errors.New("order cannot move to that status")
	ErrNothingToOrder = errors.New("cart is empty")
)

var transitions = map[string]map[string]bool{
	models.StatusBidding:  {models.StatusAccepted: true, models.StatusCancelled: true},
	models.StatusAccepted: {models.StatusPaid: true, models.StatusCancelled: true},
}

// CanTransition reports whether an order may move from one status to another.
func CanTransition(from, to string) bool {
	return transitions[from][to]
}

// ValidateBid checks a shop's bid against the order it is bidding on.
func ValidateBid(order *models.Order, amount float64) error {
	if order.Status != models.StatusBidding {
		return ErrNotBidding
	}
	if amount > order.Subtotal+0.001 {
		return ErrBidTooHigh
	}
	return nil
}

// Round2 rounds to paise.
func Round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// ApplyBid returns the order's new tax and total when the basket price is
// replaced by the accepted bid. Delivery and platform fee stay as quoted at
// checkout; the coupon discount is capped at the bid; tax is recomputed at
// the same rate the catalogue service used.
func ApplyBid(order *models.Order, bidAmount float64) (discount, tax, total float64) {
	discount = math.Min(order.Discount, bidAmount)

	rate := 0.0
	if taxable := order.Subtotal - order.Discount; taxable > 0 {
		rate = order.Tax / taxable
	}
	tax = Round2((bidAmount - discount) * rate)
	total = Round2(bidAmount - discount + tax + order.Delivery + order.PlatformFee)
	return Round2(discount), tax, total
}

// ToPaise converts rupees to the smallest currency unit for Stripe.
func ToPaise(rupees float64) int64 {
	return int64(math.Round(rupees * 100))
}
