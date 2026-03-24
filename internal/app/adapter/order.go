package adapter

import (
	"time"

	"github.com/lib/pq"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
)

type Order struct {
	ID                int                   `gorm:"primary_key" json:"id"`
	OrderSourceIDs    pq.Int64Array         `gorm:"type:int64[]" json:"order_source_ids"`
	DeliveryTypeID    int                   `json:"delivery_type_id"`
	OrderStatusID     int                   `json:"order_status_id"`
	OrderStatus       model.OrderStatus     `json:"order_status"`
	Cost              *string               `json:"cost"`
	PrePayment        int                   `json:"pre_payment"`
	PaymentTypeID     *int                  `json:"payment_type_id"`
	AlreadyPaid       bool                  `json:"already_paid"`
	ClientID          int                   `json:"client_id"`
	Client            *model.Client         `gorm:"foreignkey:client_id;references:id" json:"client"`
	UerID             int                   `json:"user_id"`
	User              *model.User           `gorm:"foreignkey:user_id;references:id" json:"user"`
	Bouquets          []*model.OrderBouquet `json:"bouquets"`
	Comment           string                `json:"comment"`
	CreatedAt         time.Time             `json:"created_at"`
	Date              time.Time             `json:"date"`
	DeliveryTime      string                `json:"delivery_time"`
	TimesOfDay        model.TimesOfDayType  `json:"times_of_day"`
	Incognito         bool                  `json:"incognito"`
	IsRecipientClient bool                  `json:"is_recipient_client"`
	RecipientID       *int                  `json:"recipient_id"`
	Recipient         *model.Client         `json:"recipient"`
	DeliveryCost      int                   `json:"delivery_cost"`
	Coordinates       string                `json:"coordinates"`
	AddresseeName     string                `json:"addressee_name"`
	AddresseePhone    string                `json:"addressee_phone"`
	Address           string                `json:"address"`
	Entrance          string                `json:"entrance"`
	Flat              string                `json:"flat"`
	Floor             string                `json:"floor"`
	IsPrinted         bool                  `json:"is_printed"`
	BitOrderID        int                   `json:"bit_order_id"`

	CourierID int `json:"courier_id"`

	IsPhoto     bool `json:"is_photo"`
	IsPhoneCall bool `json:"is_phone_call"`
}

func OrderToJSON(o *model.Order) *Order {
	return &Order{
		ID:                o.ID,
		OrderSourceIDs:    o.OrderSourceIDs,
		DeliveryTypeID:    o.DeliveryTypeID,
		Cost:              o.Cost,
		PrePayment:        o.PrePayment,
		PaymentTypeID:     o.PaymentTypeID,
		AlreadyPaid:       o.AlreadyPaid,
		OrderStatusID:     o.OrderStatusID,
		OrderStatus:       o.OrderStatus,
		ClientID:          *o.ClientID,
		Client:            o.Client,
		UerID:             o.UserID,
		User:              o.User,
		Bouquets:          o.Bouquets,
		Comment:           o.Comment,
		CreatedAt:         o.CreatedAt,
		Date:              o.Date,
		DeliveryTime:      o.DeliveryTime,
		TimesOfDay:        o.TimesOfDay,
		Incognito:         o.Incognito,
		IsRecipientClient: o.IsRecipientClient,
		RecipientID:       o.RecipientID,
		Recipient:         o.Recipient,
		DeliveryCost:      o.DeliveryCost,
		Coordinates:       o.Coordinates,
		AddresseeName:     o.AddresseeName,
		AddresseePhone:    o.AddresseePhone,
		Address:           o.Address,
		Entrance:          o.Entrance,
		Flat:              o.Flat,
		Floor:             o.Floor,
		IsPrinted:         o.IsPrinted,
		CourierID:         *o.CourierID,
		BitOrderID:        int(o.BitOrderID),
		IsPhoto:           o.IsPhoto,
		IsPhoneCall:       o.IsPhoneCall,
	}
}
