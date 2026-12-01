package models

// PreCheckoutQuery https://core.telegram.org/bots/api#precheckoutquery
type PreCheckoutQuery struct {
	From             *User      `json:"from"`
	OrderInfo        *OrderInfo `json:"order_info,omitempty"`
	ID               string     `json:"id"`
	Currency         string     `json:"currency"`
	InvoicePayload   string     `json:"invoice_payload"`
	ShippingOptionID string     `json:"shipping_option_id,omitempty"`
	TotalAmount      int        `json:"total_amount"`
}
