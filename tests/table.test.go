package tests

import (
	"testing"

	// Use Testify 
	"github.com/stretchr/testify/assert"
)

func TestCalculateDiscount(t *testing.T) {
	tests := []struct {
		name   string
		amount int
		isVIP  bool
		want   int
	}{
		{
			name:   "small order - no discount",
			amount: 50,
			isVIP:  false,
			want:   0,
		},
		{
			name:   "medium order - 10% discount",
			amount: 150,
			isVIP:  false,
			want:   15,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := utils.CalculateDiscount(tc.amount, tc.isVIP)
			assert.Equal(t, tc.want, got)
		})
	}
}
