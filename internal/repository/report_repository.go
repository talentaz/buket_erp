package repository

import (
	"errors"
	"time"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const reportTypeTName = "report_types"
const reportDayTName = "report_day"

type ReportRepository struct {
	db *gorm.DB
}

type ReportFilter struct {
	ReportTypeID int
	StartDate    time.Time
	EndDate      time.Time
}

type GoodsReportFilter struct {
	ReportTypeID int
	GoodsID      int
	StartDate    time.Time
	EndDate      time.Time
}

func NewReportRepo(db *gorm.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (re *ReportRepository) GetReports(filter ReportFilter) ([]*model.Report, error) {
	var reports []*model.Report

	switch filter.ReportTypeID {
	case 1: // report type is good
		if err := re.db.Table("goods AS g").
			Select("g.id AS id, g.name AS name, COALESCE(SUM(bg.count), 0) AS quantity, COALESCE(SUM(bg.original_price*bg.count), 0) AS sum").
			Joins("LEFT JOIN (SELECT good_id, count, original_price FROM bouquet_goods WHERE created_at BETWEEN ? AND ?) AS bg ON g.id = bg.good_id", filter.StartDate, filter.EndDate).
			Group("g.id, g.name").
			Having("COALESCE(SUM(bg.count), 0) > 0 OR COALESCE(SUM(bg.original_price), 0) > 0").
			Scan(&reports).Error; err != nil {
			return nil, err
		}
	default:
		// Handle other report types or return an empty result set
		return nil, nil
	}

	return reports, nil
}

func (re *ReportRepository) GetReportTypeList() ([]*model.ReportType, error) {
	db := re.db.Table(reportTypeTName)
	var reportType []*model.ReportType
	db = db.Find(&reportType)
	if db.Error != nil {
		return nil, db.Error
	}

	return reportType, nil
}

func (re *ReportRepository) BouquetsReport(filter GoodsReportFilter) ([]*model.BouquetReport, error) {
	db := re.db.Table(bouquetTName).
		Joins("LEFT JOIN bouquet_goods ON bouquet_goods.bouquet_id = bouquets.id").
		Joins("LEFT JOIN goods ON goods.id = bouquet_goods.good_id").
		Preload("Florist").
		Preload("Client").
		Preload("CreatedBy").
		Preload("BouquetGoods.Good").
		Preload("OrderBouquet").
		Group("bouquets.id").
		Order("bouquets.id")

	if filter.GoodsID != 0 {
		db.Where("goods.id = ?", filter.GoodsID)
	}

	if !filter.StartDate.IsZero() {
		db.Where("bouquets.created_at >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		db.Where("bouquets.created_at <= ?", filter.EndDate)
	}

	var report []*model.BouquetReport
	db = db.Find(&report)
	if db.Error != nil {
		return nil, db.Error
	}

	return report, nil
}

func (re *ReportRepository) OrderReport(filter GoodsReportFilter) ([]*model.OrderReport, error) {
	db := re.db.Table(orderTName).
		Joins("LEFT JOIN bouquets ON bouquets.order_id = orders.id").
		Joins("LEFT JOIN bouquet_goods ON bouquet_goods.bouquet_id = bouquets.id").
		Joins("LEFT JOIN goods ON goods.id = bouquet_goods.good_id").
		Preload("User").
		Preload("Client").
		Preload("Courier").
		Preload("OrderBouquets").
		Preload("OrderStatus").
		Group("orders.id").
		Order("orders.id")

	if filter.GoodsID != 0 {
		db.Where("goods.id = ?", filter.GoodsID)
	}

	if !filter.StartDate.IsZero() {
		db.Where("orders.created_at >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		db.Where("orders.created_at <= ?", filter.EndDate)
	}

	var report []*model.OrderReport
	db = db.Find(&report)
	if db.Error != nil {
		return nil, db.Error
	}

	return report, nil
}

func (re *ReportRepository) Create(financialReportDay *model.FinancialReportDay) (*model.FinancialReportDay, error) {
	db := re.db.Table(reportDayTName).Create(financialReportDay)
	if db.Error != nil {
		return nil, db.Error
	}

	return financialReportDay, nil
}

func (re *ReportRepository) GetByDate(date time.Time) (*model.FinancialReportDay, error) {
	reportDay := &model.FinancialReportDay{}
	db := re.db.Table(reportDayTName).
		Where("date = ?", date).
		First(reportDay)

	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			// Return a reportDay with ID set to 0 if no record is found
			return &model.FinancialReportDay{ID: 0}, nil
		}
		return nil, db.Error // Return the error if there is another issue
	}

	return reportDay, nil
}

func (re *ReportRepository) GetByMonth(startDate time.Time, endDate time.Time) ([]*model.FinancialReportDay, error) {
	// Return empty slice if dates are invalid (following your zero-check pattern)
	if startDate.IsZero() || endDate.IsZero() {
		return []*model.FinancialReportDay{}, nil
	}

	var reportDays []*model.FinancialReportDay

	// Query with BETWEEN and ordered by date (similar to your Order("sort_index"))
	err := re.db.Table(reportDayTName).
		Where("date BETWEEN ? AND ?", startDate, endDate).
		Order("date ASC").
		Find(&reportDays).Error

	if err != nil {
		return nil, err
	}

	// Return empty slice instead of nil (consistent with your style)
	if len(reportDays) == 0 {
		return []*model.FinancialReportDay{}, nil
	}

	return reportDays, nil
}
