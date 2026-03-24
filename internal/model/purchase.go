package model

import "time"

// type PurchaseOperationType string

// const (
// 	InvalidOpType     PurchaseOperationType = ""
// 	ComingOpType      PurchaseOperationType = "coming"
// 	RevaluationOpType PurchaseOperationType = "revaluation"
// 	InventoryOpType   PurchaseOperationType = "inventory"
// 	DefectOpType      PurchaseOperationType = "defect"
// )

type Purchase struct {
	ID             int             `gorm:"primary_key" json:"id"`
	PurchaseGoods  []*PurchaseGood `gorm:"foreignkey:purchase_id;references:id" json:"purchase_goods"`
	PurchaseTypeID int             `json:"purchase_type_id"`
	ClientID       int             `json:"client_id"`
	Client         *Client         `gorm:"foreignkey:client_id;references:id" json:"client"`
	UserID         int             `json:"user_id"`
	User           *User           `gorm:"foreignkey:user_id;references:id" json:"user"`
	Revaluation    float32         `json:"revaluation"`
	IsDeleted      bool            `json:"-"`
	Arrival        float32         `json:"arrival"`
	Amount         float32         `json:"amount"`
	Markup         *float64        `json:"markup"`
	CreatedAt      time.Time       `json:"created_at"`
}

type PurchaseTypeList struct {
	ID     int    `gorm:"primary_key" json:"id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Active bool   `json:"active"`
}

type PurchaseGood struct {
	ID         int     `gorm:"primary_key" json:"id"`
	PurchaseID int     `gorm:"foreignkey:purchase_id;references:id" json:"purchase_id"`
	OldPrice   int     `json:"old_price"`
	NewPrice   int     `json:"new_price"`
	OldStock   float32 `json:"old_stock"`
	NewStock   float32 `json:"new_stock"`
	GoodID     int     `json:"good_id"`
	Good       *Good   `gorm:"foreignkey:good_id;references:id" json:"-"`
}
