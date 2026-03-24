package model

import (
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

//type PaymentTypeID string

const (
// InvalidPaymentType  PaymentTypeID = ""
// CashPaymentType     PaymentTypeID = "cash"
// YandexPaymentType   PaymentTypeID = "yandex"
// CardPaymentType     PaymentTypeID = "card"
// TerminalPaymentType PaymentTypeID = "terminal"
// сделать оплаты  оставить 1 системную
// BalancePaymentType     PaymentTypeID = "balance"
// PresentPaymentType     PaymentTypeID = "present"
// ReturnPaymentType      PaymentTypeID = "return"
// CollectionPaymentType  PaymentTypeID = "collection"
// ExpensesPaymentType    PaymentTypeID = "expenses"
// TerminalUG2PaymentType PaymentTypeID = "terminal_ug2"
// TinkiffPaymentType     PaymentTypeID = "tinkoff"
// GazpromPaymentType     PaymentTypeID = "gazprom"
// AdjustmentPaymentType  PaymentTypeID = "adjustment"
)

type PaymentTypeCode string

// const (
// 	BalancePaymentTypeCode PaymentTypeCode = "balance"
// )

type PaymentType struct {
	ID             int            `gorm:"primary_key" json:"id"`
	Name           string         `json:"name"`
	Code           string         `json:"code"`
	System         bool           `json:"system"`
	PaymentOption  int            `json:"payment_option"`
	DeviceIp       string         `json:"device_ip"`
	Vat            string         `json:"vat"`
	BankSuccessUrl string         `json:"bank_success_url"`
	BankFailUrl    string         `json:"bank_fail_url"`
	BankToken      string         `json:"bank_token"`
	Sort           int            `json:"sort"`
	IsClose        bool           `json:"is_close"`
	ClientID       *int           `gorm:"foreignkey:client_id;references:id" json:"client_id"`
	Client         *Client        `json:"client"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type PaymentTypeSort struct {
	ID   int `gorm:"primary_key" json:"id"`
	Sort int `json:"sort"`
}

type Bouquet struct {
	ID              int            `gorm:"primary_key" json:"id"`
	FloristID       *int           `gorm:"foreignkey:user_id;references:id" json:"florist_id"`
	Florist         *User          `json:"florist"`
	OrderID         *int           `gorm:"foreignkey:order_id;references:id" json:"order_id"`
	Order           *Order         `json:"order"`
	ClientID        int            `gorm:"foreignkey:client_id;references:id" json:"client_id"`
	Client          *Client        `json:"client"`
	BouquetGoods    []*BouquetGood `json:"goods"`
	TotalCost       int            `json:"total_cost"`
	DecorPercent    int            `json:"decor_percent"`
	DecorCost       int            `json:"decor_cost"`
	DeliveryCost    int            `json:"delivery_cost"`
	DeliveryComment string         `json:"delivery_comment"`
	SalePercent     int            `json:"sale_percent"`
	SumSale         int            `json:"sum_sale"`
	// PaymentTypeID      int  `gorm:"foreignkey:payment_type_id;references:id" json:"payment_type_id"`
	Payments           []*Payment   `json:"payments"`
	SumDecorAdditional int          `json:"sum_decor_additional"`
	Comment            string       `json:"comment"`
	IsActive           bool         `json:"is_active"`
	OrderBouquetID     *int         `json:"order_bouquet_id"`
	IsPhoto            bool         `json:"is_photo"`
	BouquetSync        *BouquetSync `json:"bouquet_sync"`
	CreatedByID        int          `gorm:"foreignkey:user_id;references:id" json:"created_by_id"`
	StoreID            int          `gorm:"foreignkey:store_id;references:id" json:"store_id"`
	Store              *Store       `json:"store"`
	CreatedBy          *User        `json:"created_by"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time
}

// old user
// new user
// florist
// comment

// delete bouquet
// delete goods
// revert payments if balance

type Payment struct {
	ID                      int          `gorm:"primary_key" json:"id"`
	PaymentTypeID           int          `gorm:"foreignkey:payment_type_id;references:id"  json:"payment_type_id"`
	PaymentType             *PaymentType `json:"payment_type"`
	BouquetID               int          `gorm:"foreignkey:bouquet_id;references:id" json:"bouquet_id"`
	Bouquet                 *Bouquet     `json:"bouquet"`
	Amount                  int          `json:"amount"`
	ClientID                *int         `gorm:"foreignkey:client_id;references:id" json:"client_id"`
	Client                  *Client      `json:"client"`
	BillHistory             *BillHistory `gorm:"foreignkey:payment_id;references:id" json:"bill_history"`
	Comment                 string       `json:"comment"`
	CreatedByID             int          `gorm:"foreignkey:user_id;references:id" json:"created_by_id"`
	CreatedBy               *User        `json:"created_by"`
	IsRefund                bool         `json:"is_refund"`
	PaymentTypeBeforeRefund *int         `json:"payment_type_before_refund"`
	StoreID                 int          `json:"store_id"`
	BankOrderID             string       `json:"bank_order_id"`
	ClosePayment            bool         `json:"close_payment"`
	CreatedAt               time.Time    `json:"created_at"`
}

type BouquetGood struct {
	ID            int       `gorm:"primary_key" json:"id"`
	BouquetID     int       `gorm:"foreignkey:bouquet_id;references:id" json:"bouquet_id"`
	Count         float32   `json:"count"`
	GoodID        int       `gorm:"foreignkey:good_id;references:id" json:"good_id"`
	Good          *Good     `json:"good"`
	OriginalPrice int       `json:"original_price"`
	CreatedAt     time.Time `json:"created_at"`
}

type BouquetSync struct {
	ID                   int           `gorm:"primary_key" json:"id"`
	BouquetID            int           `gorm:"foreignkey:bouquet_id;references:id" json:"bouquet_id"`
	BitElementID         int           `json:"bit_element_id"`
	BitCategoryID        pq.Int64Array `gorm:"type:int64[]" json:"bit_category_id"`
	SyncIsActive         bool          `json:"sync_is_active"`
	Sort                 int           `json:"sort"`
	BouquetName          string        `json:"bouquet_name"`
	Stock                float32       `json:"stock"`
	Path                 string        `json:"path"`
	B24BouquetShowActive bool          `json:"b24_bouquet_show_active"`
	SearchBouquetName    *string       `json:"search_bouquet_name"`
}

type VendoTek struct {
	ID        int       `gorm:"primary_key" json:"id"`
	BizID     int       `json:"biz_id"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
