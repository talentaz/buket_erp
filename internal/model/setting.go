package model

type SettingRemote struct {
	ID                    int     `json:"id"`
	User                  string  `json:"user"`
	DB                    string  `json:"db"`
	Password              string  `json:"password"`
	Host                  string  `json:"host"`
	StoreID               int     `json:"store_id"`
	ClientID              int     `json:"client_id"`
	Client                *Client `gorm:"foreignkey:client_id;references:id" json:"client"`
	UserID                int     `json:"user_id"`
	CollectorID           int     `json:"collector_id"`
	CronIsActive          bool    `json:"cron_is_active"`
	GoodsSyncActive       bool    `json:"goods_sync_active"`
	GoodsStockCronActive  bool    `json:"goods_stock_cron_active"`
	IpAddress             string  `json:"ip_address"`
	Active                bool    `json:"active"`
}

type FieldMapping struct {
	ID           int    `json:"id"`
	MappingField string `json:"mapping_field"`
	SyncCode     string `json:"sync_code"`
	StoreID      int    `json:"store_id"`
}
