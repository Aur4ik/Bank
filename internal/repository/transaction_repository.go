package repository

import (
	"context"

	"github.com/Aur4ik/Bank_system/internal/models"
)

func (r *UserRepo) GetTransactions(ctx context.Context, userID, accountID uint) ([]models.Transaction, error) {
	query := `
	SELECT t.id, t.account_id, t.type, t.amount, COALESCE(t.description, ''), t.created_at
	FROM transactions t
	JOIN accounts a ON a.id = t.account_id
	WHERE t.account_id = $1 AND a.user_id = $2
	ORDER BY t.created_at DESC
	`

	rows, err := r.db.Query(ctx, query, accountID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := make([]models.Transaction, 0)
	for rows.Next() {
		var transaction models.Transaction
		if err := rows.Scan(
			&transaction.ID,
			&transaction.AccountID,
			&transaction.Type,
			&transaction.Amount,
			&transaction.Description,
			&transaction.CreatedAt,
		); err != nil {
			return nil, err
		}
		transactions = append(transactions, transaction)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return transactions, nil
}
