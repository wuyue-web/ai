package models

import "time"

type Target struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	URL       string            `json:"url"`
	AuthType  string            `json:"auth_type"`
	Group     string            `json:"group"`
	VerifyURL string            `json:"verify_url"`
	Headers   map[string]string `json:"headers"`
	Proxy     string            `json:"proxy"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}
