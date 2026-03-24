package model

import (
	"time"
)

type BillHistory struct {
	ID        int       `gorm:"primary_key" json:"id"`
	ClientID  int       `gorm:"index;foreignkey:client_id;references:client_id" json:"client_id"`
	Bill      int       `json:"bill"`
	PaymentID int       `json:"payment_id"`
	CreatedAt time.Time `json:"created_at"`
}
