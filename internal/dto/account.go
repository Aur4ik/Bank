package dto

type CreateAccountRequest struct {
	Currency string `json:"currency" binding:"required,len=3"`
}

type AccountResponse struct {
	ID        uint   `json:"id"`
	UserID    uint   `json:"user_id"`
	Number    string `json:"number"`
	Balance   string `json:"balance"`
	Currency  string `json:"currency"`
	CreatedAt string `json:"created_at"`
	Status    string `json:"status"`
}

type MoneyRequest struct {
	Amount      string `json:"amount" binding:"required"`
	Description string `json:"description"`
}

type TransferRequest struct {
	ToAccountID     uint   `json:"to_account_id"`
	ToAccountNumber string `json:"to_account_number"`
	Amount          string `json:"amount" binding:"required"`
	Description     string `json:"description"`
}
type BalanceResponse struct {
	AccountID uint   `json:"account_id"`
	Number    string `json:"number"`
	Balance   string `json:"balance"`
	Currency  string `json:"currency"`
}
