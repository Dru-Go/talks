func TestCalculateDiscount(t *testing.T) {
    tests := []struct {
        name   string
        amount int
        isVIP  bool
        want   int
    }{
        {"small order", 50, false, 0},
        {"medium order", 150, false, 15},
        {"VIP customer", 200, true, 40},
    }

    for _, tc := range tests {
        tc := tc // capture range variable
        t.Run(tc.name, func(t *testing.T) {
            t.Parallel()                    // ← Enable parallel execution
            got := calculateDiscount(tc.amount, tc.isVIP)
            assert.Equal(t, tc.want, got)
        })
    }
}