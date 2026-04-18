package utils

func CalculateDiscount(amount int, isVIP bool) int { // HL1
	if amount < 100 {
		return 0
	}
	if isVIP {
		return amount * 20 / 100
	}
	return amount * 10 / 100
}
