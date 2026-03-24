package model

import "github.com/lib/pq"

const (
	AdminGroupCode = "admin"
)

type Group struct {
	ID      int           `gorm:"primary_key" json:"id"`
	Name    string        `json:"name"`
	Code    string        `json:"code"`
	System  bool          `json:"system"`
	PageIDs pq.Int64Array `gorm:"type:int64[]" json:"page_ids"`
}
