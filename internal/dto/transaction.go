package dto

type TransactionResponse struct {
	ID          uint   `json:"id"`
	AccountID   uint   `json:"account_id"`
	Type        string `json:"type"`
	Amount      string `json:"amount"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}
