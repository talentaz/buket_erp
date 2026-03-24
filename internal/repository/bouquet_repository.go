package repository

import (
	"strings"
	"time"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const bouquetTName = "bouquets"
const bouquetGoodsTName = "bouquet_goods"
const VendoTekTName = "vendotek"

type BouquetRepository struct {
	db *gorm.DB
}

type BouquetListFilter struct {
	Limit         int
	Page          int
	ClientID      int
	ManagerID     int
	StartDate     time.Time
	EndDate       time.Time
	PaymentTypeID int
	StoreID       int
}

func NewBouquetRepo(db *gorm.DB) *BouquetRepository {
	return &BouquetRepository{db: db}
}

func (br *BouquetRepository) Create(bouquet *model.Bouquet) (*model.Bouquet, error) {
	db := br.db.Table(bouquetTName).Create(bouquet)
	if db.Error != nil {
		return nil, db.Error
	}

	return bouquet, nil
}

func (br *BouquetRepository) List(filter *BouquetListFilter, orderBy []OrderByCriteria) ([]*model.Bouquet, error) {
	db := br.db.Table(bouquetTName).
		Preload("Florist").
		Preload("Client").
		Preload("CreatedBy").
		Preload("Payments").
		Preload("BouquetSync")
	db.Limit(filter.Limit)
	offset := (filter.Limit * filter.Page) - filter.Limit
	// add order created_at

	if filter.Page > 1 && offset >= 0 {
		db.Offset(offset)
	}

	if filter.ClientID != 0 {
		db.Where("bouquets.client_id = ?", filter.ClientID)
	}

	if filter.ManagerID != 0 {
		db.Where("bouquets.created_by_id = ?", filter.ManagerID)
	}

	if filter.StoreID != 0 {
		db.Where("bouquets.store_id = ?", filter.StoreID)
	}

	if filter.PaymentTypeID != 0 {
		// Assuming "payment_type_id" is a column in the "payments" table
		db = db.Joins("INNER JOIN payments ON bouquets.id = payments.bouquet_id").
			Where("payments.payment_type_id = ?", filter.PaymentTypeID)
	}

	if !filter.StartDate.IsZero() {
		db.Where("bouquets.created_at >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		db.Where("bouquets.created_at <= ?", filter.EndDate)
	}
	joinMap := map[string]string{
		"clients": "LEFT JOIN clients ON bouquets.client_id = clients.id",
		"florist": "LEFT JOIN clients ON bouquets.florist_id = clients.id",
		"users":   "LEFT JOIN users ON bouquets.created_by_id = users.id",
	}
	if len(orderBy) > 0 {
		for _, criteria := range orderBy {
			parts := strings.Split(criteria.Field, ".")
			if len(parts) == 1 {
				// Single field
				if criteria.Type == "desc_nulls_last" {
					db = db.Order(parts[0] + " DESC NULLS LAST")
				} else if criteria.Type == "asc_nulls_last" {
					db = db.Order(parts[0] + " ASC NULLS LAST")
				}
			} else if len(parts) == 2 {
				// Relationship field
				switch parts[0] {
				case "clients":
					if criteria.Type == "desc_nulls_last" {
						db = db.Joins(joinMap["clients"]).
							Order(parts[0] + "." + parts[1] + " DESC NULLS LAST")
					} else if criteria.Type == "asc_nulls_last" {
						db = db.Joins(joinMap["clients"]).
							Order(parts[0] + "." + parts[1] + " ASC NULLS LAST")
					}
				case "florist":
					if criteria.Type == "desc_nulls_last" {
						db = db.Joins(joinMap["florist"]).
							Order("clients" + "." + parts[1] + " DESC NULLS LAST")
					} else if criteria.Type == "asc_nulls_last" {
						db = db.Joins(joinMap["florist"]).
							Order("clients" + "." + parts[1] + " ASC NULLS LAST")
					}
				case "users":
					if criteria.Type == "desc_nulls_last" {
						db = db.Joins(joinMap["users"]).
							Order(parts[0] + "." + parts[1] + " DESC NULLS LAST")
					} else if criteria.Type == "asc_nulls_last" {
						db = db.Joins(joinMap["users"]).
							Order(parts[0] + "." + parts[1] + " ASC NULLS LAST")
					}
				}
			}
		}
	} else {
		db = db.Order("id desc")
	}

	var bouquets []*model.Bouquet
	db = db.Find(&bouquets)
	if db.Error != nil {
		return nil, db.Error
	}

	return bouquets, nil
}

func (br *BouquetRepository) GetByID(id int) (*model.Bouquet, error) {
	bouquet := &model.Bouquet{}
	db := br.db.Table(bouquetTName).
		Preload("Florist").
		Preload("Client").
		Preload("CreatedBy").
		Preload("Payments").
		Preload("BouquetGoods").
		Preload("BouquetGoods.Good").
		Preload("BouquetSync").
		Preload("Store").
		Where("id = ?", id).
		First(bouquet)

	if db.Error != nil {
		return nil, db.Error
	}

	return bouquet, nil
}

func (br *BouquetRepository) GetByClientID(ClientId int) ([]*model.Bouquet, error) {

	db := br.db.Table(bouquetTName).
		Preload("BouquetGoods").
		Preload("BouquetGoods.Good").
		Preload("BouquetSync").
		Where("client_id = ?", ClientId)

	db = db.Order("id desc")
	var bouquets []*model.Bouquet
	db = db.Find(&bouquets)
	if db.Error != nil {
		return nil, db.Error
	}

	return bouquets, nil
}

func (br *BouquetRepository) Update(ent *model.Bouquet) error {
	db := br.db.Table(bouquetTName).Save(ent)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (br *BouquetRepository) UpdateSync(bouquet *model.Bouquet) error {

	db := br.db.Table(bouquetTName).Save(bouquet)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (br *BouquetRepository) GetByGoodsID(id int) ([]*model.BouquetGood, error) {
	var bouquetGoods []*model.BouquetGood

	db := br.db.Table(bouquetGoodsTName).Where("good_id = ?", id).Find(&bouquetGoods)
	if db.Error != nil {
		return nil, db.Error
	}

	return bouquetGoods, nil
}

func (br *BouquetRepository) GetBouquetIDByClientID(BitClientID int) ([]int, error) {
	var bouquetIDs []int
	err := br.db.Table(bouquetTName).
		Select("id").
		Where("client_id = ?", BitClientID).
		Pluck("id", &bouquetIDs).Error // Use Pluck to get only the IDs

	if err != nil {
		return nil, err // Return the error if any occurs
	}

	return bouquetIDs, nil // Return the slice of IDs
}

func (br *BouquetRepository) GetByGoodsAndBouquetID(goodID int, bouquetIDs []int) ([]*model.BouquetGood, error) {
	var bouquetGoods []*model.BouquetGood

	db := br.db.Table(bouquetGoodsTName).
		Where("good_id = ? AND bouquet_id IN (?)", goodID, bouquetIDs).
		Find(&bouquetGoods)
	if db.Error != nil {
		return nil, db.Error
	}

	return bouquetGoods, nil
}

func (br *BouquetRepository) GetByBouquetID(bouquetID int) ([]*model.BouquetGood, error) {
	var bouquetGoods []*model.BouquetGood

	db := br.db.Table(bouquetGoodsTName).
		Preload("Good").
		Where("bouquet_id = ?", bouquetID).
		Find(&bouquetGoods)
	if db.Error != nil {
		return nil, db.Error
	}

	return bouquetGoods, nil
}

func (br *BouquetRepository) UpdateByGoodsID(id int, originalPrice int) error {
	db := br.db.Table(bouquetGoodsTName).
		Where("good_id = ?", id).
		Update("original_price", originalPrice)

	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (br *BouquetRepository) UpdateBouquet(id int, totalCost int, decorCost int) error {
	db := br.db.Table(bouquetTName).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"total_cost": totalCost,
			"decor_cost": decorCost,
		})

	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (br *BouquetRepository) UpdateClientID(id int, clientID int) error {
	db := br.db.Table(bouquetTName).
		Where("id = ?", id).
		Update("client_id", clientID)

	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (br *BouquetRepository) CreateVendoTK(vendortek *model.VendoTek) (*model.VendoTek, error) {
	db := br.db.Table(VendoTekTName).Create(vendortek)
	if db.Error != nil {
		return nil, db.Error
	}

	return vendortek, nil
}

func (br *BouquetRepository) GetVendoTK(id int, types string) (*model.VendoTek, error) {

	vendoTek := &model.VendoTek{}
	db := br.db.Table(VendoTekTName).
		Where("biz_id = ?", id).
		Where("type = ?", types).
		First(vendoTek)

	if db.Error != nil {
		return nil, db.Error
	}

	return vendoTek, nil
}

func (br *BouquetRepository) GetVendoTKByID(id int) (*model.VendoTek, error) {

	vendoTek := &model.VendoTek{}
	db := br.db.Table(VendoTekTName).
		Where("id = ?", id).
		First(vendoTek)

	if db.Error != nil {
		return nil, db.Error
	}

	return vendoTek, nil
}

func (br *BouquetRepository) UpdateVendoTK(id int, status string) error {

	db := br.db.Table(VendoTekTName).
		Where("id = ?", id).
		Update("status", status)

	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (br *BouquetRepository) GetBetween(startTime time.Time, endTime time.Time) ([]*model.Bouquet, error) {
	var Bouquets []*model.Bouquet

	db := br.db.Table(bouquetTName).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Find(&Bouquets)

	if db.Error != nil {
		return nil, db.Error
	}

	return Bouquets, nil
}

func (br *BouquetRepository) CalculateToPayDelivery(startTime, endTime time.Time) (int, error) {
	var total int

	// First query: Bouquets created in period that are active with orders
	var createdActive []struct {
		TotalCost int `gorm:"column:total_sum"`
	}
	err := br.db.Table(bouquetTName).
		Select("COALESCE(SUM(total_cost), 0) as total_sum").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("is_active = ?", true).
		Where("order_id IS NOT NULL").
		Scan(&createdActive).Error
	if err != nil {
		return 0, err
	}

	// Second query: Bouquets created in period, updated later, with orders
	var createdUpdated []struct {
		TotalCost int `gorm:"column:total_sum"`
	}
	err = br.db.Table(bouquetTName).
		Select("COALESCE(SUM(total_cost), 0) as total_sum").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("updated_at >= ?", endTime).
		Where("order_id IS NOT NULL").
		Scan(&createdUpdated).Error
	if err != nil {
		return 0, err
	}

	// Third query: Bouquets created before but returned in period
	var returned []struct {
		TotalCost int `gorm:"column:total_sum"`
	}
	err = br.db.Table(bouquetTName).
		Select("COALESCE(SUM(total_cost), 0) as total_sum").
		Where("updated_at BETWEEN ? AND ?", startTime, endTime).
		Where("created_at <= ?", startTime).
		Scan(&returned).Error
	if err != nil {
		return 0, err
	}

	// Calculate final total
	total = createdActive[0].TotalCost +
		createdUpdated[0].TotalCost -
		returned[0].TotalCost

	return total, nil
}

// DeliveryRepository calculates delivery costs
func (br *BouquetRepository) CalculateDelivery(startTime, endTime time.Time) (int, error) {
	// First part of the UNION query (created_at between dates and is_active)
	var firstPart struct {
		Amount int `gorm:"column:delivery_amount"`
	}

	err := br.db.Table("bouquets").
		Select("COALESCE(SUM(delivery_cost), 0) AS delivery_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("is_active != false").
		Scan(&firstPart).Error

	if err != nil {
		return 0, err
	}

	// Second part of the UNION query (created_at between dates and updated_at >= endTime)
	var secondPart struct {
		Amount int `gorm:"column:delivery_amount"`
	}

	err = br.db.Table("bouquets").
		Select("COALESCE(SUM(delivery_cost), 0) AS delivery_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("updated_at >= ?", endTime).
		Scan(&secondPart).Error

	if err != nil {
		return 0, err
	}

	// Subtraction part (updated_at between dates, created_at <= startTime, and is_active != true)
	var subtractPart struct {
		Amount int `gorm:"column:delivery_amount"`
	}

	err = br.db.Table("bouquets").
		Select("COALESCE(SUM(delivery_cost), 0) AS delivery_amount").
		Where("updated_at BETWEEN ? AND ?", startTime, endTime).
		Where("created_at <= ?", startTime).
		Where("is_active != true").
		Scan(&subtractPart).Error

	if err != nil {
		return 0, err
	}

	// Calculate the final result: (first + second) - subtract
	total := (firstPart.Amount + secondPart.Amount) - subtractPart.Amount
	return total, nil
}

// DecorationRepository calculates decoration costs
func (br *BouquetRepository) CalculateDecoration(startTime, endTime time.Time) (int, error) {
	// First part (decor_cost for active bouquets created in period)
	var firstPart struct {
		Amount int `gorm:"column:decoration_amount"`
	}

	err := br.db.Table("bouquets").
		Select("COALESCE(SUM(decor_cost), 0) AS decoration_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("is_active != false").
		Scan(&firstPart).Error

	if err != nil {
		return 0, err
	}

	// Second part (sum_decor_additional for bouquets created in period)
	var secondPart struct {
		Amount int `gorm:"column:decoration_amount"`
	}

	err = br.db.Table("bouquets").
		Select("COALESCE(SUM(sum_decor_additional), 0) AS decoration_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Scan(&secondPart).Error

	if err != nil {
		return 0, err
	}

	// Third part (decor_cost for bouquets created in period but updated after end)
	var thirdPart struct {
		Amount int `gorm:"column:decoration_amount"`
	}

	err = br.db.Table("bouquets").
		Select("COALESCE(SUM(decor_cost), 0) AS decoration_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("updated_at >= ?", endTime).
		Scan(&thirdPart).Error

	if err != nil {
		return 0, err
	}

	// Subtraction part (decor_cost for bouquets updated in period but created before start)
	var subtractPart struct {
		Amount int `gorm:"column:decoration_amount"`
	}

	err = br.db.Table("bouquets").
		Select("COALESCE(SUM(decor_cost), 0) AS decoration_amount").
		Where("updated_at BETWEEN ? AND ?", startTime, endTime).
		Where("created_at <= ?", startTime).
		Scan(&subtractPart).Error

	if err != nil {
		return 0, err
	}

	// Calculate the final result: (first + second + third) - subtract
	total := (firstPart.Amount + secondPart.Amount + thirdPart.Amount) - subtractPart.Amount
	return total, nil
}

// DiscountRepository calculates discounts
func (br *BouquetRepository) CalculateDiscount(startTime, endTime time.Time) (int, error) {
	// First part of the UNION query (created_at between dates and is_active)
	var firstPart struct {
		Amount int `gorm:"column:discount_amount"`
	}

	err := br.db.Table("bouquets").
		Select("COALESCE(SUM(sum_sale), 0) AS discount_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("is_active != false").
		Scan(&firstPart).Error

	if err != nil {
		return 0, err
	}

	// Second part of the UNION query (created_at between dates and updated_at >= endTime)
	var secondPart struct {
		Amount int `gorm:"column:discount_amount"`
	}

	err = br.db.Table("bouquets").
		Select("COALESCE(SUM(sum_sale), 0) AS discount_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("updated_at >= ?", endTime).
		Scan(&secondPart).Error

	if err != nil {
		return 0, err
	}

	// Subtraction part (updated_at between dates and created_at <= startTime)
	var subtractPart struct {
		Amount int `gorm:"column:discount_amount"`
	}

	err = br.db.Table("bouquets").
		Select("COALESCE(SUM(sum_sale), 0) AS discount_amount").
		Where("updated_at BETWEEN ? AND ?", startTime, endTime).
		Where("created_at <= ?", startTime).
		Scan(&subtractPart).Error

	if err != nil {
		return 0, err
	}

	// Calculate the final result: (first + second) - subtract
	total := (firstPart.Amount + secondPart.Amount) - subtractPart.Amount
	return total, nil
}

// CalculateToPay calculates total bouquet costs to pay
func (br *BouquetRepository) CalculateToPay(startTime, endTime time.Time) (int, error) {
	// First part of the UNION query (created_at between dates and is_active)
	var firstPart struct {
		Amount int `gorm:"column:to_pay_amount"`
	}

	err := br.db.Table("bouquets").
		Select("COALESCE(SUM(total_cost), 0) AS to_pay_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("is_active != false").
		Scan(&firstPart).Error

	if err != nil {
		return 0, err
	}

	// Second part of the UNION query (created_at between dates and updated_at >= endTime)
	var secondPart struct {
		Amount int `gorm:"column:to_pay_amount"`
	}

	err = br.db.Table("bouquets").
		Select("COALESCE(SUM(total_cost), 0) AS to_pay_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("updated_at >= ?", endTime).
		Scan(&secondPart).Error

	if err != nil {
		return 0, err
	}

	// Subtraction part (updated_at between dates and created_at <= startTime)
	var subtractPart struct {
		Amount int `gorm:"column:to_pay_amount"`
	}

	err = br.db.Table("bouquets").
		Select("COALESCE(SUM(total_cost), 0) AS to_pay_amount").
		Where("updated_at BETWEEN ? AND ?", startTime, endTime).
		Where("created_at <= ?", startTime).
		Scan(&subtractPart).Error

	if err != nil {
		return 0, err
	}

	// Calculate the final result: (first + second) - subtract
	total := (firstPart.Amount + secondPart.Amount) - subtractPart.Amount
	return total, nil
}
