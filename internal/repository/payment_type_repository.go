package repository

import (
	"fmt"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const paymentTypesTName = "payment_types"

type PaymentTypeRepository struct {
	db *gorm.DB
}

func NewPaymentTypeRepo(db *gorm.DB) *PaymentTypeRepository {
	return &PaymentTypeRepository{db: db}
}

func (ptr *PaymentTypeRepository) Create(paymentType *model.PaymentType) (*model.PaymentType, error) {
	db := ptr.db.Table(paymentTypesTName).Create(paymentType)
	if db.Error != nil {
		return nil, db.Error
	}

	return paymentType, nil
}

func (ptr *PaymentTypeRepository) Update(paymentType *model.PaymentType) error {
	db := ptr.db.Table(paymentTypesTName).Save(paymentType)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (ptr *PaymentTypeRepository) List() ([]*model.PaymentType, error) {
	db := ptr.db.Table(paymentTypesTName).
		Preload("Client")

	var payments []*model.PaymentType
	db = db.Where("deleted_at IS NULL").
		Order("sort ASC").
		Find(&payments)
	if db.Error != nil {
		return nil, db.Error
	}

	return payments, nil
}

func (ptr *PaymentTypeRepository) ListByClientID(clientID int) ([]*model.PaymentType, error) {
	db := ptr.db.Table(paymentTypesTName)

	if clientID == 0 {
		db = db.Where("id != ?", 1)
	}

	var payments []*model.PaymentType
	db = db.Find(&payments)
	if db.Error != nil {
		return nil, db.Error
	}

	return payments, nil
}

func (ptr *PaymentTypeRepository) GetByID(id int) (*model.PaymentType, error) {
	paymentType := &model.PaymentType{}
	db := ptr.db.Table(paymentTypesTName).
		Where("id = ?", id).
		First(paymentType)

	if db.Error != nil {
		return nil, db.Error
	}

	return paymentType, nil
}

func (ptr *PaymentTypeRepository) DeleteByID(id int) error {
	db := ptr.db.Table(paymentTypesTName).
		Where("id = ?", id).
		Delete(&model.PaymentType{})

	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (ptr *PaymentTypeRepository) UpdateSortBatch(paymentTypes []model.PaymentTypeSort) error {
	// Start building the SQL CASE statement
	caseStatement := "CASE id "
	ids := []int{}

	for _, pt := range paymentTypes {
		caseStatement += fmt.Sprintf("WHEN %d THEN %d ", pt.ID, pt.Sort)
		ids = append(ids, pt.ID)
	}
	caseStatement += "END"

	// Construct the raw SQL query
	query := fmt.Sprintf("UPDATE %s SET sort = %s WHERE id IN ?", paymentTypesTName, caseStatement)

	// Execute the raw SQL query using GORM
	if err := ptr.db.Exec(query, ids).Error; err != nil {
		return err
	}

	return nil
}
