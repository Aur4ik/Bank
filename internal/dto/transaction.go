package dto

type TransactionResponse struct {
	ID             uint   `json:"id"`
	AccountID      uint   `json:"account_id"`
	Type           string `json:"type"`
	Amount         string `json:"amount"`
	Description    string `json:"description"`
	SourceAmount   string `json:"source_amount"`
	SourceCurrency string `json:"source_currency"`
	TargetAmount   string `json:"target_amount"`
	TargetCurrency string `json:"target_currency"`
	ExchangeRate   string `json:"exchange_rate"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}
