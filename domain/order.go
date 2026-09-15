package domain

import "time"

type Order struct {
	ID                string `json:id`
	UserNumber        string `json:user_number`
	CardToken         string
	DeviceFingerprint string
	BuildingHash      string
	CreatedAt         time.Time
}
