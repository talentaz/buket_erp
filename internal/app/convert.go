package app

import (
	"database/sql"
	"time"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
)

type Bouquet struct {
	ID                 int                  `json:"id"`
	FloristID          *int                 `json:"florist_id"`
	Florist            *model.User          `json:"florist"`
	OrderID            *int                 `json:"order_id"`
	Order              *model.Order         `json:"-"`
	ClientID           int                  `json:"client_id"`
	Client             *model.Client        `json:"client"`
	BouquetGoods       []*model.BouquetGood `json:"goods"`
	TotalCost          int                  `json:"total_cost"`
	DecorPercent       int                  `json:"decor_percent"`
	DecorCost          int                  `json:"decor_cost"`
	DeliveryCost       int                  `json:"delivery_cost"`
	DeliveryComment    string               `json:"delivery_comment"`
	SalePercent        int                  `json:"sale_percent"`
	SumSale            int                  `json:"sum_sale"`
	Payments           []*Payment           `json:"payments"`
	SumDecorAdditional int                  `json:"sum_decor_additional"`
	Comment            string               `json:"comment"`
	IsActive           bool                 `json:"is_active"`
	OrderBouquetID     sql.NullInt32        `json:"order_bouquet_id"`
	BouquetSync        *model.BouquetSync   `json:"bouquet_sync"`
	StoreID            int                  `json:"store_id"`
	Store              *model.Store         `json:"store"`
	CreatedByID        int                  `json:"created_by_id"`
	CreatedBy          *model.User          `json:"created_by"`
	CreatedAt          time.Time            `json:"created_at"`
}

type Payment struct {
	ID            int           `gorm:"primary_key" json:"id"`
	PaymentTypeID int           `json:"payment_type_id"`
	BouquetID     int           `json:"bouquet_id"`
	Bouquet       *Bouquet      `json:"-"`
	Amount        int           `json:"amount"`
	ClientID      int           `json:"client_id"`
	Client        *model.Client `json:"client"`
	Comment       string        `json:"comment"`
	CreatedByID   int           `json:"created_by_id"`
	CreatedBy     *model.User   `json:"created_by"`
	CreatedAt     time.Time     `json:"created_at"`
}

func PaymentToJSON(payment *model.Payment) *Payment {
	return &Payment{
		ID:            payment.ID,
		PaymentTypeID: payment.PaymentTypeID,
		BouquetID:     payment.BouquetID,
		Amount:        payment.Amount,
		ClientID:      *payment.ClientID,
		Client:        payment.Client,
		Comment:       payment.Comment,
		CreatedByID:   payment.CreatedByID,
		CreatedBy:     payment.CreatedBy,
		CreatedAt:     payment.CreatedAt,
	}
}

func PaymentsToJSON(modelPayments []*model.Payment) []*Payment {
	payments := make([]*Payment, 0, len(modelPayments))
	for _, p := range modelPayments {
		payments = append(payments, PaymentToJSON(p))
	}

	return payments
}

func BouquetsToJSON(bouquetsModel []*model.Bouquet) []*Bouquet {
	result := make([]*Bouquet, 0, len(bouquetsModel))
	for _, b := range bouquetsModel {
		result = append(result, BouquetToJSON(b))
	}

	return result
}

func BouquetToJSON(bouquetModel *model.Bouquet) *Bouquet {
	bouquet := &Bouquet{
		ID:                 bouquetModel.ID,
		FloristID:          bouquetModel.FloristID,
		Florist:            bouquetModel.Florist,
		OrderID:            bouquetModel.OrderID,
		Order:              bouquetModel.Order,
		ClientID:           bouquetModel.ClientID,
		Client:             bouquetModel.Client,
		BouquetGoods:       bouquetModel.BouquetGoods,
		TotalCost:          bouquetModel.TotalCost,
		DecorPercent:       bouquetModel.DecorPercent,
		DecorCost:          bouquetModel.DecorCost,
		DeliveryCost:       bouquetModel.DeliveryCost,
		DeliveryComment:    bouquetModel.DeliveryComment,
		SalePercent:        bouquetModel.SalePercent,
		SumSale:            bouquetModel.SumSale,
		Payments:           PaymentsToJSON(bouquetModel.Payments),
		SumDecorAdditional: bouquetModel.SumDecorAdditional,
		Comment:            bouquetModel.Comment,
		IsActive:           bouquetModel.IsActive,
		BouquetSync:        bouquetModel.BouquetSync,
		StoreID:            bouquetModel.StoreID,
		Store:              bouquetModel.Store,
		CreatedByID:        bouquetModel.CreatedByID,
		CreatedBy:          bouquetModel.CreatedBy,
		CreatedAt:          bouquetModel.CreatedAt,
	}

	return bouquet
}
