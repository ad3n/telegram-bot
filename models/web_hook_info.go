package models

// WebhookInfo https://core.telegram.org/bots/api#webhookinfo
type WebhookInfo struct {
	URL                          string   `json:"url"`
	IPAddress                    string   `json:"ip_address,omitempty"`
	LastErrorMessage             string   `json:"last_error_message,omitempty"`
	AllowedUpdates               []string `json:"allowed_updates,omitempty"`
	PendingUpdateCount           int      `json:"pending_update_count"`
	LastErrorDate                int      `json:"last_error_date,omitempty"`
	LastSynchronizationErrorDate int      `json:"last_synchronization_error_date,omitempty"`
	MaxConnections               int      `json:"max_connections,omitempty"`
	HasCustomCertificate         bool     `json:"has_custom_certificate"`
}
