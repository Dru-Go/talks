package tests

import (
	"testing"
)

func TestCalculateDiscount1(t *testing.T) {
	discount := utils.CalculateDiscount(50, false)
	if discount != 0 {
		t.Errorf("Expected 0, got %d", discount)
	}

	discount = utils.CalculateDiscount(150, false)
	if discount != 15 {
		t.Errorf("Expected 15, got %d", discount)
	}

	discount = utils.CalculateDiscount(200, true)
	if discount != 40 {
		t.Errorf("Expected 40, got %d", discount)
	}
}
