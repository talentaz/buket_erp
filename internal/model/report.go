package model

import (
	"time"

	"github.com/lib/pq"
)

type Report struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Sum      float64 `json:"sum"`
	Quantity float64 `json:"quantity"`
}

type ReportType struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Active bool   `json:"active"`
}

type BouquetReport struct {
	ID                 int            `gorm:"primary_key" json:"id"`
	FloristID          *int           `gorm:"foreignkey:user_id;references:id" json:"florist_id"`
	Florist            *User          `json:"florist"`
	OrderID            *int           `gorm:"foreignkey:order_id;references:id" json:"order_id"`
	Order              *Order         `json:"order"`
	ClientID           int            `gorm:"foreignkey:client_id;references:id" json:"client_id"`
	Client             *Client        `json:"client"`
	BouquetGoods       []*BouquetGood `gorm:"foreignkey:BouquetID;references:ID" json:"bouquet_goods"`
	TotalCost          int            `json:"total_cost"`
	DecorPercent       int            `json:"decor_percent"`
	DecorCost          int            `json:"decor_cost"`
	DeliveryCost       int            `json:"delivery_cost"`
	DeliveryComment    string         `json:"delivery_comment"`
	SalePercent        int            `json:"sale_percent"`
	SumSale            int            `json:"sum_sale"`
	SumDecorAdditional int            `json:"sum_decor_additional"`
	Comment            string         `json:"comment"`
	IsActive           bool           `json:"is_active"`
	OrderBouquetID     *int           `json:"order_bouquet_id"`
	OrderBouquet       *OrderBouquet  `gorm:"foreignkey:OrderBouquetID;references:ID" json:"order_bouquet"`
	IsPhoto            bool           `json:"is_photo"`
	CreatedByID        int            `gorm:"foreignkey:user_id;references:id" json:"created_by_id"`
	CreatedBy          *User          `json:"created_by"`
	CreatedAt          time.Time      `json:"created_at"`
}

type OrderReport struct {
	ID             int           `gorm:"primary_key" json:"id"`
	OrderSourceIDs pq.Int64Array `gorm:"type:int64[]" json:"order_source_ids"`
	DeliveryTypeID int           `json:"delivery_type_id"` // +
	Cost           *string       `json:"cost"`
	PrePayment     int           `json:"pre_payment"`     // +
	PaymentTypeID  *int          `json:"payment_type_id"` //
	AlreadyPaid    bool          `json:"already_paid"`
	// if not client create client
	ClientID      *int            `json:"client_id"`
	ClientName    *string         `json:"client_name"`
	ClientPhone   *string         `json:"client_phone"`
	ClientTypeID  *int            `json:"client_type_id"`
	Client        *Client         `gorm:"foreignkey:client_id;references:id" json:"client"`
	UserID        int             `json:"user_id"`
	User          *User           `gorm:"foreignkey:user_id;references:id" json:"user"`
	OrderBouquets []*OrderBouquet `gorm:"foreignkey:OrderID" json:"order_bouquets"`
	OrderStatusID int             `json:"order_status_id"`
	OrderStatus   OrderStatus     `gorm:"foreignkey:order_status_id;references:id" json:"order_status"`
	Comment       string          `json:"comment"`
	CreatedAt     time.Time       `json:"created_at"`
	CourierID     *int            `json:"courier_id"`
	Courier       *User           `gorm:"foreignkey:courier_id;references:id" json:"courier"`
	// is type delivery
	Date         time.Time      `json:"date"`
	DeliveryTime string         `json:"delivery_time"`
	TimesOfDay   TimesOfDayType `json:"times_of_day"`
}

type FinancialReportDay struct {
	ID                           int       `gorm:"primary_key" json:"id"`
	Date                         time.Time `json:"date"`
	Month                        string    `json:"month"`
	Revenue                      int       `json:"revenue"`
	NonCash                      int       `json:"non_cash"`
	TerminalShowcaseNoCommission int       `json:"terminal_showcase_no_commission"`
	AlfaNoCommission             int       `json:"alfa_no_commission"`
	ArturCollection              int       `json:"artur_collection"`
	TotalExpenses                int       `json:"total_expenses"`
	OtherExpenses                int       `json:"other_expenses"`
	PaperTransportExpenses       int       `json:"paper_transport_expenses"`
	HeliumExpenses               int       `json:"helium_expenses"`
	CardPayments                 int       `json:"card_payments"`
	FlowerPurchase               int       `json:"flower_purchase"`
	Cash                         int       `json:"cash"`
	Delivery                     int       `json:"delivery"`
	AlikBalance                  int       `json:"alik_balance"`
	Decoration                   int       `json:"decoration"`
	Discount                     int       `json:"discount"`
	Defective                    int       `json:"defective"`
	Revaluation                  float32   `json:"revaluation"`
	Packaging                    int       `json:"packaging"`
	GoodsPurchase                float32   `json:"goods_purchase"`
	GoodsReceipt                 float32   `json:"goods_receipt"`
	RozaRossiiPurchase           float32   `json:"roza_rossii_purchase"`
	Transport                    int       `json:"transport"`
	GoodsBalance                 float32   `json:"goods_balance"`
	TotalCommission              int       `json:"total_commission"`
	ToPay                        int       `json:"to_pay"`
	ToPayDelivery                int       `json:"to_pay_delivery"`
	SystemEntered                int       `json:"system_entered"`
	CreatedAt                    time.Time `json:"created_at"`
}
