package repository

import (
	"errors"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const bankTName = "bank_payments"

type BankRepository struct {
	db *gorm.DB
}

func NewBankRepo(db *gorm.DB) *BankRepository {
	return &BankRepository{db: db}
}

func (bk *BankRepository) Create(bank *model.BankPayment) (*model.BankPayment, error) {
	// Check if a record with the same OrderID exists
	var existingBank model.BankPayment
	if err := bk.db.Table(bankTName).Where("order_id = ?", bank.OrderID).First(&existingBank).Error; err == nil {
		// If found, delete the existing record
		if err := bk.db.Table(bankTName).Delete(&existingBank).Error; err != nil {
			return nil, err // Return error if deletion fails
		}
	}
	// Create the new bank record
	db := bk.db.Table(bankTName).Create(bank)
	if db.Error != nil {
		return nil, db.Error
	}

	return bank, nil
}

func (bk *BankRepository) ExistsByBankOrderID(bankOrderId string) (bool, error) {
	db := bk.db.Table(paymentTName).
		Where("bank_order_id = ?", bankOrderId).
		First(&model.Payment{})

	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return false, nil // Client does not exist
		}
		return false, db.Error // Other database error
	}

	return true, nil // Client exists
}

func (bk *BankRepository) Update(orderNumber int) (int, error) {
	// Update the status
	db := bk.db.Table(bankTName).
		Where("order_number = ?", orderNumber).
		Update("status", true)

	if db.Error != nil {
		return 0, db.Error
	}

	// Retrieve the order_id after the update
	var orderID int
	err := bk.db.Table(bankTName).
		Where("order_number = ?", orderNumber).
		Select("order_id").
		Scan(&orderID).Error

	if err != nil {
		return 0, err
	}

	return orderID, nil
}
