package model

import "github.com/lib/pq"

type Good struct {
	ID                int           `gorm:"primary_key" json:"id"`
	Name              string        `json:"name"`
	IsDeleted         bool          `json:"is_deleted"`
	Price             int           `json:"price"`
	SortIndex         int           `json:"sort_index"`
	Stock             float32       `json:"stock"`
	Color             string        `json:"color"`
	BitElementID      int           `json:"bit_element_id"`
	BitCategoryID     pq.Int64Array `gorm:"type:int64[]" json:"bit_category_id"`
	SyncIsActive      bool          `json:"sync_is_active"`
	B24GoodShowActive bool          `json:"b24_good_show_active"`
	StoreActive       bool          `json:"store_active"`
	StoreID           int           `gorm:"foreignkey:store_id;references:id" json:"store_id"`
	Store             Store         `json:"store"`
}

type SearchGoods struct {
	ID     int    `gorm:"primary_key" json:"id"`
	Name   string `json:"name"`
	Source string `json:"source"`
}
