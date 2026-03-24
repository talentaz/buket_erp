package model

import "time"

type BankPayment struct {
	OrderID     int       `gorm:"primary_key" json:"order_id"`
	OrderNumber int       `json:"order_number"`
	BankOrderID string    `json:"bank_order_id"`
	Status      bool      `json:"status"`
	BankUrl     string    `json:"bank_url"`
	CreatedAt   time.Time `json:"created_at"`
}
