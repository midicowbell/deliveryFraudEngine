package domain

import "time"

type Order struct {
	ID                string    `json:"id"`
	UserNumber        string    `json:"user_number"`
	CardToken         string    `json:"card_token"`
	DeviceFingerprint string    `json:"device_fingerprint"`
	BuildingHash      string    `json:"buildinghash"`
	CreatedAt         time.Time `json:"created_at"`
}
