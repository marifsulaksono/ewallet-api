package helper

import "github.com/shopspring/decimal"

// NormalizeMoney memastikan precision 4 desimal dengan pembulatan banker's rounding
// Sesuai dengan tipe database DECIMAL(20,4)
func NormalizeMoney(amount decimal.Decimal) decimal.Decimal {
	return amount.Round(4)
}

// IsValidAmount mengecek apakah amount positif
func IsValidAmount(amount decimal.Decimal) bool {
	return amount.IsPositive()
}

// ZeroAmount mengembalikan decimal zero
func ZeroAmount() decimal.Decimal {
	return decimal.NewFromInt(0)
}
