package models

import "time"

type Transaction struct {
	ID          uint
	AccountID   uint
	Type        string
	Amount      string
	Description string
	CreatedAt   time.Time
}
