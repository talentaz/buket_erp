package repository

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const paymentTName = "payments"

type PaymentRepository struct {
	db *gorm.DB
}

type PaymentListFilter struct {
	Limit         int
	Page          int
	ClientID      int
	ManagerID     int
	PaymentTypeID int
	StoreID       int
	BouquetID     int
	StartDate     time.Time
	EndDate       time.Time
	ClosePayment  bool
}

func NewPaymentRepo(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (pr *PaymentRepository) List(filter *PaymentListFilter, orderBy []OrderByCriteria) ([]*model.Payment, error) {
	// subquery := pr.db.Table(paymentTName).
	// 	Select("bouquet_id").
	// 	Where("payment_type_id = 8")
	db := pr.db.Table(paymentTName).
		// Joins("LEFT JOIN bouquets ON bouquets.id = payments.bouquet_id").
		// Joins("LEFT JOIN bill_histories ON bill_histories.payment_id = payments.id").
		// Where("payment_type_id = 8 OR bouquet_id NOT IN (?)", subquery).
		Preload("Client").
		Preload("Bouquet").
		Preload("CreatedBy").
		Preload("BillHistory")
	// Preload("BillHistory", func(db *gorm.DB) *gorm.DB { //get latest info
	// 	return db.Order("id DESC").Limit(1)
	// })
	// db := pr.db.Table(paymentTName).
	// 	Select("payments.*, bill_histories.bill as bill_history").
	// 	Joins("LEFT JOIN bill_histories ON payments.client_id = bill_histories.client_id").
	// 	Where("payment_type_id = 8 OR bouquet_id NOT IN (?)", subquery).
	// 	Preload("Client").
	// 	Preload("CreatedBy")
	db.Limit(filter.Limit)
	offset := (filter.Limit * filter.Page) - filter.Limit

	if filter.Page > 1 && offset >= 0 {
		db.Offset(offset)
	}

	if filter.ClientID != 0 {
		db.Where("payments.client_id = ?", filter.ClientID)
	}

	if filter.ManagerID != 0 {
		db.Where("payments.created_by_id = ?", filter.ManagerID)
	}

	if filter.BouquetID != 0 {
		db.Where("CAST(payments.bouquet_id AS TEXT) LIKE ?", "%"+fmt.Sprint(filter.BouquetID)+"%").
			Where("payments.payment_type_id = 1") //balance type
	}

	if filter.PaymentTypeID != 0 {
		db.Where("payments.payment_type_id = ?", filter.PaymentTypeID)
	}
	if filter.StoreID != 0 {
		db.Where("payments.store_id = ?", filter.StoreID)
	}

	if !filter.StartDate.IsZero() {
		db.Where("payments.created_at >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		db.Where("payments.created_at <= ?", filter.EndDate)
	}

	if filter.ClosePayment {
		db.Where("payments.close_payment = ?", true)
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

	var payments []*model.Payment
	db = db.Find(&payments)
	if db.Error != nil {
		return nil, db.Error
	}

	return payments, nil
}

func (pr *PaymentRepository) CloseOfPayment(filter *PaymentListFilter) ([]*model.Payment, error) {
	db := pr.db.Table(paymentTName)

	if !filter.StartDate.IsZero() {
		db = db.Where("payments.created_at >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		db = db.Where("payments.created_at <= ?", filter.EndDate)
	}

	var results []struct {
		PaymentTypeID int `gorm:"column:payment_type_id"`
		Amount        int `gorm:"column:amount"`
	}

	db = db.Select("payment_type_id, SUM(amount) as total_amount").
		Group("payment_type_id").
		Scan(&results)

	if db.Error != nil {
		return nil, db.Error
	}

	// Convert the results to the desired output format
	var payments []*model.Payment
	for _, result := range results {
		payments = append(payments, &model.Payment{
			PaymentTypeID: result.PaymentTypeID,
			Amount:        result.Amount,
		})
	}

	return payments, nil
}

func (pr *PaymentRepository) GetByID(id int) (*model.Payment, error) {
	payment := &model.Payment{}
	db := pr.db.Table(paymentTName).
		Where("bouquet_id = ?", id).
		First(payment)

	if db.Error != nil {
		return nil, db.Error
	}

	return payment, nil
}

func (pr *PaymentRepository) GetByBouquetID(id int) (*model.Payment, error) {
	payment := &model.Payment{}
	db := pr.db.Table(paymentTName).
		Where("bouquet_id = ?", id).
		Where("payment_type_id = ?", 16). // vendor Card type
		First(payment)

	if db.Error != nil {
		return nil, db.Error
	}

	return payment, nil
}

// GetAllByBouquetID gets all payments for a specific bouquet
func (pr *PaymentRepository) GetAllByBouquetID(bouquetID int) ([]*model.Payment, error) {
	var payments []*model.Payment
	db := pr.db.Table(paymentTName).
		Where("bouquet_id = ?", bouquetID).
		Find(&payments)

	if db.Error != nil {
		return nil, db.Error
	}

	return payments, nil
}

// update is_refund to old payment id
func (pr *PaymentRepository) UpdateIsRefund(paymentID int) error {
	db := pr.db.Table(paymentTName).
		Where("id =?", paymentID).
		Update("is_refund", true)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

// UpdateIsRefundBatch updates is_refund flag for multiple payment IDs
func (pr *PaymentRepository) UpdateIsRefundBatch(paymentIDs []int) error {
	if len(paymentIDs) == 0 {
		return nil
	}

	db := pr.db.Table(paymentTName).
		Where("id IN ?", paymentIDs).
		Update("is_refund", true)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

// refund payment
func (pr *PaymentRepository) Create(Payment *model.Payment) (*model.Payment, error) {
	db := pr.db.Table(paymentTName).Create(Payment)
	if db.Error != nil {
		// Check if it's a unique constraint violation for bank_order_id
		if strings.Contains(db.Error.Error(), "idx_payments_bank_order_id_unique") ||
			strings.Contains(db.Error.Error(), "duplicate key value violates unique constraint") {
			return nil, errors.New("Bank Payment is created already.")
		}
		return nil, db.Error
	}

	return Payment, nil
}

func (pr *PaymentRepository) GetBetween(startTime time.Time, endTime time.Time) ([]*model.Payment, error) {
	var payments []*model.Payment

	db := pr.db.Table(paymentTName).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Find(&payments)

	if db.Error != nil {
		return nil, db.Error
	}

	return payments, nil
}

// update comment
func (pr *PaymentRepository) UpdateComment(comment string) (*model.Payment, error) {
	payment := &model.Payment{}
	db := pr.db.Table(paymentTName).
		Order("id desc").
		First(payment)

	if db.Error != nil {
		return nil, db.Error
	}

	// Update the Amount field
	payment.Comment = comment
	if err := pr.db.Save(payment).Error; err != nil {
		return nil, err
	}

	return payment, nil
}

// update amount when payment_type_id = 1 (На баланс)
func (pr *PaymentRepository) UpdateLatestPaymentAmount(newAmount int) (*model.Payment, error) {
	payment := &model.Payment{}
	db := pr.db.Table(paymentTName).
		Order("id desc").
		First(payment)

	if db.Error != nil {
		return nil, db.Error
	}

	// Update the Amount field
	payment.Amount = -newAmount
	if err := pr.db.Save(payment).Error; err != nil {
		return nil, err
	}

	return payment, nil
}

func (pr *PaymentRepository) GetLatestPayment() (*model.Payment, error) {
	payment := &model.Payment{}
	db := pr.db.Table(paymentTName).
		Order("id desc").
		First(payment)

	if db.Error != nil {
		return nil, db.Error
	}

	return payment, nil
}

func (pr *PaymentRepository) UpdatePayment(id int, amount int) error {
	db := pr.db.Table(paymentTName).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"amount": amount,
		})

	if db.Error != nil {
		return db.Error
	}

	return nil
}

// calc 1month revenue
func (pr *PaymentRepository) CalcRevenueByMonth(startTime time.Time, endTime time.Time) (int, error) {
	var revenue struct {
		Revenue int
	}

	// Payment types to include (positive payments)
	positivePaymentTypes := []int{16, 17, 18, 15, 9, 4, 14, 3, 11, 12, 5, 2, 10}
	// Refund types to include (payment_type_id = 8 with these before_refund values)
	refundPaymentTypes := []int{15, 9, 4, 3, 11, 10, 5, 2}

	err := pr.db.Table("payments").
		Select("SUM(CASE WHEN payment_type_id IN (?) THEN amount ELSE 0 END) + "+
			"SUM(CASE WHEN payment_type_id = 8 AND payment_type_before_refund IN (?) THEN amount ELSE 0 END) AS revenue",
			positivePaymentTypes, refundPaymentTypes).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("(payment_type_id IN (?) OR (payment_type_id = 8 AND payment_type_before_refund IN (?)))",
			positivePaymentTypes, refundPaymentTypes).
		Scan(&revenue).Error

	if err != nil {
		return 0, err
	}

	return revenue.Revenue, nil
}

func (pr *PaymentRepository) CalcDefectAmount(startTime time.Time, endTime time.Time) (int, error) {
	var defect1 int
	var defect2 int
	var total int

	// Calculate first part (payment_type_id = 1 AND client_id = 1934)
	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0)").
		Where("payment_type_id = 1").
		Where("client_id = 1934").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Scan(&defect1).Error
	if err != nil {
		return 0, fmt.Errorf("failed to calculate defect1: %v", err)
	}

	// Calculate second part (client_id = 1935)
	err = pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0)").
		Where("client_id = 1935").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Scan(&defect2).Error
	if err != nil {
		return 0, fmt.Errorf("failed to calculate defect2: %v", err)
	}

	total = defect1 + defect2
	return total, nil
}

func (pr *PaymentRepository) CalculateNonCash(startTime time.Time, endTime time.Time) (int, error) {
	var nonCash struct {
		Amount int `gorm:"column:non_cash_amount"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS non_cash_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("(payment_type_id = ?) OR (payment_type_id = ? AND payment_type_before_refund = ?)",
			9, 8, 9).
		Scan(&nonCash).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate non-cash amount: %v", err)
	}

	return nonCash.Amount, nil
}

func (pr *PaymentRepository) CalculateTerminalShowcase(startTime time.Time, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:terminal_showcase_amount"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS terminal_showcase_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("(payment_type_id IN (?, ?, ?)) OR (payment_type_id = ? AND payment_type_before_refund IN (?, ?, ?))",
			2, 5, 10, 8, 2, 5, 10).
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate terminal showcase amount: %v", err)
	}

	return result.Amount, nil
}

func (pr *PaymentRepository) CalculateAlfaPayments(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:alfa_amount"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS alfa_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("(payment_type_id IN (3, 17, 18)) OR (payment_type_id = 8 AND payment_type_before_refund = 3)").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate alfa payments: %v", err)
	}
	return result.Amount, nil
}

// ArturCollectionRepository calculates collection amounts
func (pr *PaymentRepository) CalculateArturCollection(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:collection_amount"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS collection_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 7 AND client_id = 1904").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate artur collection: %v", err)
	}
	return result.Amount, nil
}

// TotalExpensesRepository calculates all expenses
func (pr *PaymentRepository) CalculateTotalExpenses(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:total_expenses"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS total_expenses").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 6").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate total expenses: %v", err)
	}
	return result.Amount, nil
}

// OtherExpensesRepository calculates other expenses
func (pr *PaymentRepository) CalculateOtherExpenses(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:other_expenses"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS other_expenses").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 6 AND client_id = 2399").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate other expenses: %v", err)
	}
	return result.Amount, nil
}

// PaperTransportExpensesRepository calculates paper/transport expenses
func (pr *PaymentRepository) CalculatePaperTransportExpenses(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:paper_transport_expenses"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS paper_transport_expenses").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 6 AND client_id = 2162").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate paper transport expenses: %v", err)
	}
	return result.Amount, nil
}

// HeliumExpensesRepository calculates helium expenses
func (pr *PaymentRepository) CalculateHeliumExpenses(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:helium_expenses"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS helium_expenses").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 6 AND client_id = 2244").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate helium expenses: %v", err)
	}
	return result.Amount, nil
}

// CardPaymentsRepository calculates card payments
func (pr *PaymentRepository) CalculateCardPayments(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:card_payments"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS card_payments").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("(payment_type_id = 11) OR (payment_type_id = 8 AND payment_type_before_refund = 11)").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate card payments: %v", err)
	}
	return result.Amount, nil
}

// FlowerPurchaseRepository calculates flower purchases
func (pr *PaymentRepository) CalculateFlowerPurchase(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:flower_purchase"`
	}

	flowerClientIDs := []int{3879, 21685, 17528, 3920, 3879, 2362}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS flower_purchase").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 6 AND client_id IN (?)", flowerClientIDs).
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate flower purchase: %v", err)
	}
	return result.Amount, nil
}

// CashRepository calculates cash amounts
func (pr *PaymentRepository) CalculateCash(startTime, endTime time.Time) (int, error) {
	var cashPayments struct{ Amount int }
	var cashRefunds struct{ Amount int }
	var expenses struct{ Amount int }
	var collection struct{ Amount int }

	// Get cash payments
	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 4").
		Scan(&cashPayments).Error
	if err != nil {
		return 0, fmt.Errorf("failed to calculate cash payments: %v", err)
	}

	// Get cash refunds
	err = pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 8 AND payment_type_before_refund = 4").
		Scan(&cashRefunds).Error
	if err != nil {
		return 0, fmt.Errorf("failed to calculate cash refunds: %v", err)
	}

	// Get expenses
	err = pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 6").
		Scan(&expenses).Error
	if err != nil {
		return 0, fmt.Errorf("failed to calculate expenses: %v", err)
	}

	// Get collection
	err = pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 7 AND client_id = 1904").
		Scan(&collection).Error
	if err != nil {
		return 0, fmt.Errorf("failed to calculate collection: %v", err)
	}

	return cashPayments.Amount - expenses.Amount - collection.Amount + cashRefunds.Amount, nil
}

// DefectiveRepository calculates defective amounts
func (pr *PaymentRepository) CalculateDefective(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:defective_amount"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS defective_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("(payment_type_id = 1 AND client_id = 1934) OR client_id = 1935").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate defective: %v", err)
	}
	return result.Amount, nil
}

// PackagingRepository calculates packaging expenses
func (pr *PaymentRepository) CalculatePackaging(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:packaging_amount"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS packaging_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 6 AND client_id = 1936").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate packaging: %v", err)
	}
	return result.Amount, nil
}

// TransportRepository calculates transport expenses
func (pr *PaymentRepository) CalculateTransport(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:transport_amount"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS transport_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 6 AND client_id = 1940").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate transport: %v", err)
	}
	return result.Amount, nil
}

// CommissionRepository calculates commission amounts
func (pr *PaymentRepository) CalculateCommission(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:commission_amount"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS commission_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("payment_type_id = 14").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate commission: %v", err)
	}
	return result.Amount, nil
}

// SystemEnteredRepository calculates system-entered amounts
func (pr *PaymentRepository) CalculateSystemEntered(startTime, endTime time.Time) (int, error) {
	var result struct {
		Amount int `gorm:"column:system_entered_amount"`
	}

	err := pr.db.Table("payments").
		Select("COALESCE(SUM(amount), 0) AS system_entered_amount").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Where("created_by_id = 1").
		Scan(&result).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate system entered: %v", err)
	}
	return result.Amount, nil
}
