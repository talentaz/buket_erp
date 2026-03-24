package repository

import (
	"errors"
	"time"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const billHistoryTName = "bill_histories"

type BillHistoryRepository struct {
	db *gorm.DB
}

type BillHistoryListFilter struct {
	Limit     int
	Page      int
	ClientID  int
	StartDate time.Time
	EndDate   time.Time
}

func NewBillHistoryRepo(db *gorm.DB) *BillHistoryRepository {
	return &BillHistoryRepository{db: db}
}

func (bhr *BillHistoryRepository) GetBillHistory(filter *BillHistoryListFilter) ([]*model.BillHistory, error) {

	db := bhr.db.Table(billHistoryTName)

	db.Limit(filter.Limit)
	offset := (filter.Limit * filter.Page) - filter.Limit

	if filter.Page > 1 && offset >= 0 {
		db.Offset(offset)
	}

	if filter.ClientID != 0 {
		db.Where("client_id = ?", filter.ClientID)
	}

	if !filter.StartDate.IsZero() {
		db.Where("created_at >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		db.Where("created_at <= ?", filter.EndDate)
	}

	if db.Error != nil {
		return nil, db.Error
	}

	var bill []*model.BillHistory
	db = db.Find(&bill)
	if db.Error != nil {
		return nil, db.Error
	}

	return bill, nil
}

func (bhr *BillHistoryRepository) Create(Bill *model.BillHistory) (*model.BillHistory, error) {
	// db := bhr.db.Table(billHistoryTName).Create(Bill)
	// if db.Error != nil {
	// 	return nil, db.Error
	// }

	// return Bill, nil
	// Check if there is already a BillHistory record associated with the payment_id
	existingBill := &model.BillHistory{}
	err := bhr.db.Table(billHistoryTName).
		Where("payment_id = ?", Bill.PaymentID).
		First(existingBill).Error

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		// If no record found, create a new BillHistory
		db := bhr.db.Table(billHistoryTName).Create(Bill)
		if db.Error != nil {
			return nil, db.Error
		}
	} else {
		// If a record already exists, update it
		existingBill.ClientID = Bill.ClientID
		existingBill.Bill = Bill.Bill

		db := bhr.db.Table(billHistoryTName).Save(existingBill)
		if db.Error != nil {
			return nil, db.Error
		}
		Bill = existingBill // Update the original Bill object with the updated values
	}

	return Bill, nil
}
