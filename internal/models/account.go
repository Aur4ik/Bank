package models

import "time"

type Account struct {
	ID        uint
	UserID    uint
	Number    string
	Balance   string
	Currency  string
	CreatedAt time.Time
	Status    string
}
