package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func getExchangeRate(ctx context.Context, tx pgx.Tx, fromCurrency, toCurrency string) (string, error) {
	var rate string

	err := tx.QueryRow(
		ctx,
		`
			SELECT rate 
			FROM exchange_rates
			WHERE from_currency = $1 AND to_currency = $2	
		`,
		fromCurrency,
		toCurrency,
	).Scan(&rate)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrExchangeRateNotFound
	}
	if err != nil {
		return "", err
	}
	return rate, nil

}

func convertAmount(ctx context.Context, tx pgx.Tx, amount, rate string) (string, error) {
	var convertedAmount string

	err := tx.QueryRow(
		ctx,
		`
		SELECT ROUND(($1::numeric * $2::numeric), 2)
		`,
		amount,
		rate,
	).Scan(&convertedAmount)

	if err != nil {
		return "", err
	}

	return convertedAmount, nil
}
