package models

import "time"

type Transaction struct {
	ID             uint
	AccountID      uint
	Type           string
	Amount         string
	Description    string
	SourceAmount   string
	SourceCurrency string
	TargetAmount   string
	TargetCurrency string
	ExchangeRate   string
	Status         string
	CreatedAt      time.Time
}
