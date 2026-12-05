package helper

import (
	"testing"

	models "github.com/akgupta-47/go-service/model"
)

func order(status string) *models.Order {
	// matches the catalog service's fees for a ₹100 basket:
	// tax 5% = 5, delivery 30, platform fee 5 -> 140
	return &models.Order{
		Status:      status,
		Subtotal:    100,
		Tax:         5,
		Delivery:    30,
		PlatformFee: 5,
		Total:       140,
	}
}

func TestCanTransition(t *testing.T) {
	cases := []struct {
		from, to string
		ok       bool
	}{
		{models.StatusBidding, models.StatusAccepted, true},
		{models.StatusBidding, models.StatusCancelled, true},
		{models.StatusBidding, models.StatusPaid, false},
		{models.StatusAccepted, models.StatusPaid, true},
		{models.StatusPaid, models.StatusCancelled, false},
		{models.StatusCancelled, models.StatusBidding, false},
	}
	for _, c := range cases {
		if got := CanTransition(c.from, c.to); got != c.ok {
			t.Errorf("CanTransition(%s, %s) = %v, want %v", c.from, c.to, got, c.ok)
		}
	}
}

func TestValidateBid(t *testing.T) {
	if err := ValidateBid(order(models.StatusBidding), 90); err != nil {
		t.Fatalf("expected valid bid, got %v", err)
	}
	if err := ValidateBid(order(models.StatusBidding), 100); err != nil {
		t.Fatalf("bid equal to basket price should be allowed, got %v", err)
	}
	if err := ValidateBid(order(models.StatusBidding), 120); err != ErrBidTooHigh {
		t.Fatalf("expected ErrBidTooHigh, got %v", err)
	}
	if err := ValidateBid(order(models.StatusAccepted), 90); err != ErrNotBidding {
		t.Fatalf("expected ErrNotBidding, got %v", err)
	}
}

func TestApplyBidKeepsFeesAndRecomputesTax(t *testing.T) {
	discount, tax, total := ApplyBid(order(models.StatusBidding), 80)
	if discount != 0 || tax != 4 || total != 119 { // 80 + 4 + 30 + 5
		t.Fatalf("got discount=%v tax=%v total=%v", discount, tax, total)
	}
}

func TestApplyBidCapsDiscount(t *testing.T) {
	o := order(models.StatusBidding)
	o.Discount = 50 // e.g. WELCOME50
	o.Tax = 2.5     // 5% of (100 - 50)
	discount, tax, total := ApplyBid(o, 40)
	if discount != 40 || tax != 0 || total != 35 {
		t.Fatalf("got discount=%v tax=%v total=%v", discount, tax, total)
	}
}

func TestToPaise(t *testing.T) {
	if ToPaise(119.99) != 11999 {
		t.Fatalf("got %d", ToPaise(119.99))
	}
}
