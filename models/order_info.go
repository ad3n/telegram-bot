package models

// OrderInfo https://core.telegram.org/bots/api#orderinfo
type OrderInfo struct {
	ShippingAddress *ShippingAddress `json:"shipping_address,omitempty"`
	Name            string           `json:"name,omitempty"`
	PhoneNumber     string           `json:"phone_number,omitempty"`
	Email           string           `json:"email,omitempty"`
}
