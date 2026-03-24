package model

import (
	"time"
)

type ChangeHistory struct {
	ID             int       `gorm:"primaryKey"`
	ChangeContents string    `json:"change_contents"`
	UpdatedBy      int       `json:"updated_by"`
	BizID          int       `json:"biz_id"`
	Type           string    `json:"type"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type UserOrderHistory struct {
	ID             int       `gorm:"primaryKey"`
	ChangeContents string    `json:"change_contents"`
	UpdatedBy      int       `json:"updated_by"`
	BizID          int       `json:"biz_id"`
	Type           string    `json:"type"`
	UpdatedByName  string    `json:"updated_by_name"` // Match the alias name
	UpdatedAt      time.Time `json:"updated_at"`
}
