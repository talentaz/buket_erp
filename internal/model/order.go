package model

import (
	"time"

	"github.com/lib/pq"
)

// type OrderSourceType string

// const (
// 	InvalidOrderSourceType  OrderSourceType = ""
// 	PhoneOrderSourceType    OrderSourceType = "phone"
// 	SiteOrderSourceType     OrderSourceType = "site"
// 	ChatOrderSourceType     OrderSourceType = "chat"
// 	MyselfOrderSourceType   OrderSourceType = "myself"
// 	ViberOrderSourceType    OrderSourceType = "viber"
// 	WhatsAppOrderSourceType OrderSourceType = "whatsApp"
// )

// type OrderDeliveryType string

// const (
// 	InvalidOrderDeliveryType OrderDeliveryType = ""
// 	DeliveryDeliveryType     OrderDeliveryType = "delivery"
// 	PickupDeliveryType       OrderDeliveryType = "pickup"
// )

type TimesOfDayType string

const (
	InvalidTimesOfDayType TimesOfDayType = ""
	MorningTimesOfDayType TimesOfDayType = "morning"
	NoonTimesOfDayType    TimesOfDayType = "noon"
	EveningTimesOfDayType TimesOfDayType = "evening"
)

// type OrderStatus string

// const (
// 	InvalidOrderStatus              OrderStatus     = ""
// 	CompletedOrderStatus            OrderSourceType = "completed"
// 	AcceptedOrderStatus             OrderSourceType = "accepted"
// 	AdditionalOrderOrderStatus      OrderSourceType = "additionalOrder"
// 	DeliveredOrderStatus            OrderSourceType = "delivered"
// 	DeliveredForDeliveryOrderStatus OrderSourceType = "deliveredForDelivery"
// 	CanceledOrderStatus             OrderSourceType = "canceled"
// 	EndedOrderStatus                OrderSourceType = "ended"
// )

//
//type ChannelPayType string
//
//const (
//	// возврат
//	// безнал
//	// терминал
//	// карта
//	// Yandex
//	// Наличные
//
//	InvalidChannelPayType  ChannelPayType = ""
//	ReturnChannelPayType   ChannelPayType = "return"
//	CashlessChannelPayType ChannelPayType = "cashless"
//	TerminalChannelPayType ChannelPayType = "terminal"
//	CartChannelPayType     ChannelPayType = "cart"
//	YandexChannelPayType   ChannelPayType = "yandex"
//	CashChannelPayType     ChannelPayType = "cash"
//)

type Order struct {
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
	Bouquets      []*OrderBouquet `json:"bouquets"`
	OrderGoods    []*OrderGoods   `gorm:"foreignKey:OrderID;references:ID" json:"order_goods,omitempty"`
	OrderStatusID int             `json:"order_status_id"`
	OrderStatus   OrderStatus     `gorm:"foreignkey:order_status_id;references:id" json:"order_status"`
	Comment       string          `json:"comment"`
	CreatedAt     time.Time       `json:"created_at"`
	// is type delivery
	Date         time.Time      `json:"date"`
	DeliveryTime string         `json:"delivery_time"`
	TimesOfDay   TimesOfDayType `json:"times_of_day"`
	Incognito    bool           `json:"incognito"`
	// if this true set
	IsRecipientClient bool    `json:"is_recipient_client"`
	RecipientID       *int    `json:"recipient_id"`
	Recipient         *Client `gorm:"foreignkey:recipient_id;references:id" json:"recipient"`
	DeliveryCost      int     `json:"delivery_cost"`

	Coordinates    string `json:"coordinates"`
	AddresseeName  string `json:"addressee_name"`
	AddresseePhone string `json:"addressee_phone"`
	Address        string `json:"address"`
	Entrance       string `json:"entrance"`
	Flat           string `json:"flat"`
	Floor          string `json:"floor"`
	IsPrinted      bool   `json:"is_printed"`
	//bit24 order id
	BitOrderID int `json:"bit_order_id"`
	// Courier
	CourierID *int  `json:"courier_id"`
	Courier   *User `gorm:"foreignkey:courier_id;references:id" json:"courier"`

	IsPhoto     bool `json:"is_photo"`
	IsPhoneCall bool `json:"is_phone_call"`

	TotalCostComment string `json:"total_cost_comment"`
	IsReserved       bool   `json:"is_reserved"`
	StoreID          int    `json:"store_id"`
	DeliveryComment  string `json:"delivery_comment"`

	BankPayment *BankPayment `gorm:"foreignkey:id;references:order_id" json:"bank_payments"`
}

type OrderBouquet struct {
	ID             int           `gorm:"primary_key" json:"id"`
	Name           string        `json:"name"`
	Count          int           `json:"count"`
	Place          string        `json:"place"`
	OrderID        int           `json:"order_id"`
	Done           bool          `json:"done"`
	Blank          int           `json:"blank"`
	ReservedStatus bool          `json:"reserved_status"`
	OrderGoods     []*OrderGoods `gorm:"foreignKey:OrderBouquetID;references:ID" json:"order_goods,omitempty"`
	Source  *string `json:"source" gorm:"-"`
}

type OrderGoods struct {
	ID              int           `gorm:"primary_key" json:"id"`
	GoodID          *int          `json:"good_id"`
	Good            *Good         `gorm:"foreignKey:GoodID;references:ID" json:"good,omitempty"`
	SyncedBouquetID *int          `json:"synced_bouquet_id"`
	SyncedBouquet   *BouquetSync  `gorm:"foreignKey:SyncedBouquetID;references:BouquetID" json:"bouquet_syncs,omitempty"`
	OrderBouquetID  *int          `json:"order_bouquet_id"`
	OrderBouquet    *OrderBouquet `gorm:"foreignKey:OrderBouquetID;references:ID" json:"order_bouquet,omitempty"`
	Count           int           `json:"count"`
	Place           string        `json:"place"`
	OrderID         int           `json:"order_id"`
	Done            bool          `json:"done"`
	IsBackCharge    bool          `json:"is_back_charge"`
	ReservedStatus  bool          `json:"reserved_status"`
	Blank           int           `json:"blank"`
}

type OrderStatus struct {
	ID    int    `gorm:"primary_key" json:"id"`
	Name  string `json:"name"`
	Code  string `json:"code"`
	Color string `json:"color"`
}

type OrderSource struct {
	ID     int    `gorm:"primary_key" json:"id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Active bool   `json:"active"`
}

type OrderDeliveryType struct {
	ID     int    `gorm:"primary_key" json:"id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Active bool   `json:"active"`
}

type B24Order struct {
	ID                  int       `json:"id"`
	LID                 string    `json:"lid"`
	PersonTypeID        int       `json:"person_type_id"`
	Payed               string    `json:"payed"`
	DatePayed           time.Time `json:"date_payed"`
	EmpPayedID          int       `json:"emp_payed_id"`
	Canceled            string    `json:"canceled"`
	DateCanceled        time.Time `json:"date_canceled"`
	EmpCanceledID       int       `json:"emp_canceled_id"`
	ReasonCanceled      string    `json:"reason_canceled"`
	StatusID            string    `json:"status_id"`
	DateStatus          time.Time `json:"date_status"`
	EmpStatusID         int       `json:"emp_status_id"`
	PriceDelivery       float64   `json:"price_delivery"`
	PricePayment        float64   `json:"price_payment"`
	AllowDelivery       string    `json:"allow_delivery"`
	DateAllowDelivery   time.Time `json:"date_allow_delivery"`
	EmpAllowDeliveryID  int       `json:"emp_allow_delivery_id"`
	Deducted            string    `json:"deducted"`
	DateDeducted        time.Time `json:"date_deducted"`
	EmpDeductedID       int       `json:"emp_deducted_id"`
	ReasonUndoDeducted  string    `json:"reason_undo_deducted"`
	Marked              string    `json:"marked"`
	DateMarked          time.Time `json:"date_marked"`
	EmpMarkedID         int       `json:"emp_marked_id"`
	ReasonMarked        string    `json:"reason_marked"`
	Reserved            string    `json:"reserved"`
	Price               float64   `json:"price"`
	Currency            string    `json:"currency"`
	DiscountValue       float64   `json:"discount_value"`
	UserID              int       `json:"user_id"`
	PaySystemID         int       `json:"pay_system_id"`
	DeliveryID          string    `json:"delivery_id"`
	DateInsert          time.Time `json:"date_insert"`
	DateUpdate          time.Time `json:"date_update"`
	UserDescription     string    `json:"user_description"`
	AdditionalInfo      string    `json:"additional_info"`
	PSStatus            string    `json:"ps_status"`
	PSStatusCode        string    `json:"ps_status_code"`
	PSStatusDescription string    `json:"ps_status_description"`
	PSStatusMessage     string    `json:"ps_status_message"`
	PSSum               float64   `json:"ps_sum"`
	PSCurrency          string    `json:"ps_currency"`
	PSResponseDate      time.Time `json:"ps_response_date"`
	Comments            string    `json:"comments"`
	TaxValue            float64   `json:"tax_value"`
	StatGID             string    `json:"stat_gid"`
	SumPaid             float64   `json:"sum_paid"`
	IsRecurring         string    `json:"is_recurring"`
	RecurringID         int       `json:"recurring_id"`
	PayVoucherNum       string    `json:"pay_voucher_num"`
	PayVoucherDate      time.Time `json:"pay_voucher_date"`
	LockedBy            int       `json:"locked_by"`
	DateLock            time.Time `json:"date_lock"`
	RecountFlag         string    `json:"recount_flag"`
	AffiliateID         int       `json:"affiliate_id"`
	DeliveryDocNum      string    `json:"delivery_doc_num"`
	DeliveryDocDate     time.Time `json:"delivery_doc_date"`
	Updated1C           string    `json:"updated_1c"`
	StoreID             int       `json:"store_id"`
	OrderTopic          string    `json:"order_topic"`
	CreatedBy           int       `json:"created_by"`
	ResponsibleID       int       `json:"responsible_id"`
	CompanyID           int       `json:"company_id"`
	DatePayBefore       time.Time `json:"date_pay_before"`
	DateBill            time.Time `json:"date_bill"`
	AccountNumber       string    `json:"account_number"`
	TrackingNumber      string    `json:"tracking_number"`
	XMLID               string    `json:"xml_id"`
	ID1C                string    `json:"id_1c"`
	Version1C           string    `json:"version_1c"`
	Version             int       `json:"version"`
	ExternalOrder       string    `json:"external_order"`
	Running             string    `json:"running"`
	BXUserID            string    `json:"bx_user_id"`
	SearchContent       string    `json:"search_content"`
	IsSyncB24           string    `json:"is_sync_b24"`
}

type SaleOrder struct {
	ID  int
	LID string
	// Other fields matching the table columns...
}
