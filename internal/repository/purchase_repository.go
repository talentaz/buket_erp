package repository

import (
	"time"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const purchaseTName = "purchases"
const purchaseTypeTName = "purchase_types"

type PurchaseListFilter struct {
	Limit          int
	Page           int
	PurchaseTypeID int
	GoodID         int
	StartDate      time.Time
	EndDate        time.Time
}

type PurchaseRepository struct {
	db *gorm.DB
}

func NewPurchaseRepo(db *gorm.DB) *PurchaseRepository {
	return &PurchaseRepository{db: db}
}

func (pr *PurchaseRepository) Create(purchase *model.Purchase) (*model.Purchase, error) {
	db := pr.db.Table(purchaseTName).Create(purchase)
	if db.Error != nil {
		return nil, db.Error
	}

	return purchase, nil
}

func (pr *PurchaseRepository) List(filter *PurchaseListFilter, orderBy []OrderByCriteria) ([]*model.Purchase, error) {
	db := pr.db.Table(purchaseTName).
		Preload("Client").
		Preload("PurchaseGoods").
		Preload("User")
	// db.Limit(purchaseLimit)

	if filter.Limit > 0 {
		db.Limit(filter.Limit)
	}

	offset := (filter.Limit * filter.Page) - filter.Limit

	if filter.Page > 1 && offset >= 0 {
		db.Offset(offset)
	}

	if filter.PurchaseTypeID != 0 {
		db.Where("purchase_type_id = ?", filter.PurchaseTypeID)
	}

	if filter.GoodID != 0 {
		db = db.Joins("JOIN purchase_goods ON purchase_goods.purchase_id = purchases.id").
			Where("purchase_goods.good_id = ?", filter.GoodID)
	}

	if !filter.StartDate.IsZero() {
		db.Where("created_at >= ? ", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		db.Where("created_at <= ? ", filter.EndDate)
	}

	if len(orderBy) > 0 {
		for _, criteria := range orderBy {
			switch criteria.Type {
			case "asc_nulls_last":
				db.Order(criteria.Field + " ASC NULLS LAST")
			case "desc_nulls_last":
				db.Order(criteria.Field + " DESC NULLS LAST")
			default:
				db.Order(criteria.Field + " DESC")
			}
		}
	} else {
		db.Order("id asc")
	}

	var purchases []*model.Purchase
	db = db.Find(&purchases)
	if db.Error != nil {
		return nil, db.Error
	}

	return purchases, nil
}

func (pr *PurchaseRepository) GetByID(id int) (*model.Purchase, error) {
	p := &model.Purchase{}
	db := pr.db.Table(purchaseTName).
		Preload("Client").
		Preload("User").
		Preload("PurchaseGoods").
		Preload("PurchaseGoods.Good").
		Where("id = ?", id).
		First(p)

	if db.Error != nil {
		return nil, db.Error
	}

	return p, nil
}

func (pr *PurchaseRepository) PurcahseTypeList() ([]*model.PurchaseTypeList, error) {
	db := pr.db.Table(purchaseTypeTName).
		Order("id asc")
	var purchaseType []*model.PurchaseTypeList
	db = db.Find(&purchaseType)
	if db.Error != nil {
		return nil, db.Error
	}

	return purchaseType, nil
}

func (pr *PurchaseRepository) GetBetween(startTime time.Time, endTime time.Time) ([]*model.Purchase, error) {
	var purchases []*model.Purchase

	db := pr.db.Table(purchaseTName).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Find(&purchases)

	if db.Error != nil {
		return nil, db.Error
	}

	return purchases, nil
}

// CalculateRevaluation calculates revaluation amounts
func (pr *PurchaseRepository) CalculateRevaluation(startTime, endTime time.Time) (float32, error) {
	var result struct {
		Amount float32 `gorm:"column:revaluation_amount"`
	}

	err := pr.db.Table("purchases").
		Select("COALESCE(SUM(amount), 0) AS revaluation_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("purchase_type_id NOT IN (1, 4)").
		Scan(&result).Error

	if err != nil {
		return 0, err
	}
	return result.Amount, nil
}

// CalculateGoodsPurchase calculates goods purchase amounts
func (pr *PurchaseRepository) CalculateGoodsPurchase(startTime, endTime time.Time) (float32, error) {
	var result struct {
		Amount float32 `gorm:"column:goods_purchase_amount"`
	}

	err := pr.db.Table("purchases").
		Select("COALESCE(SUM(arrival), 0) AS goods_purchase_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("purchase_type_id NOT IN (2, 3)").
		Scan(&result).Error

	if err != nil {
		return 0, err
	}
	return result.Amount, nil
}

// CalculateGoodsReceipt calculates goods receipt amounts
func (pr *PurchaseRepository) CalculateGoodsReceipt(startTime, endTime time.Time) (float32, error) {
	var result struct {
		Amount float32 `gorm:"column:goods_receipt_amount"`
	}

	err := pr.db.Table("purchases").
		Select("COALESCE(SUM(amount), 0) AS goods_receipt_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("purchase_type_id NOT IN (2, 3)").
		Scan(&result).Error

	if err != nil {
		return 0, err
	}
	return result.Amount, nil
}

// CalculateRozaRossii calculates Roza Rossii purchase amounts
func (pr *PurchaseRepository) CalculateRozaRossii(startTime, endTime time.Time) (float32, error) {
	var result struct {
		Amount float32 `gorm:"column:roza_rossii_amount"`
	}

	err := pr.db.Table("purchases").
		Select("COALESCE(SUM(arrival), 0) AS roza_rossii_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("client_id = 1804").
		Scan(&result).Error

	if err != nil {
		return 0, err
	}
	return result.Amount, nil
}
