package models

import "time"

type ExchangeRate struct {
	ID           uint
	FromCurrency string
	ToCurrency   string
	Rate         string
	UpdatedAt    time.Time
}
