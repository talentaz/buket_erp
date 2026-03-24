package repository

import (
	"errors"
	"time"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const salaryTName = "salaries"

type SalaryRepository struct {
	db *gorm.DB
}

func NewSalaryRepo(db *gorm.DB) *SalaryRepository {
	return &SalaryRepository{db: db}
}

type SalaryFilter struct {
	UserID    int
	GroupID   int
	StartDate time.Time
	EndDate   time.Time
	Limit     int
	Page      int
}

func (sr *SalaryRepository) Create(salary *model.Salary) (*model.Salary, error) {
	db := sr.db.Table(salaryTName).Create(salary)
	if db.Error != nil {
		return nil, db.Error
	}

	return salary, nil
}

func (sr *SalaryRepository) List(filter SalaryFilter) ([]*model.Salary, error) {
	db := sr.db.Table(salaryTName).
		Preload("User").
		Preload("Group")

	db.Limit(filter.Limit)
	offset := (filter.Limit * filter.Page) - filter.Limit
	if filter.Page > 1 && offset >= 0 {
		db.Offset(offset)
	}

	if filter.UserID != 0 {
		db.Where("user_id = ?", filter.UserID)
	}

	if filter.GroupID != 0 {
		db.Where("user_group_id = ?", filter.GroupID)
	}

	if !filter.StartDate.IsZero() {
		db.Where("created_at >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		endDatePlusOne := filter.EndDate.AddDate(0, 0, 1)
		db = db.Where("created_at < ?", endDatePlusOne)
	}

	db = db.Order("id desc")

	var salary []*model.Salary
	db = db.Find(&salary)
	if db.Error != nil {
		return nil, db.Error
	}

	return salary, nil
}

func (sr *SalaryRepository) ExistSalaryDate(date string) (bool, error) {
	db := sr.db.Table(salaryTName).
		Where("effective_date = ?", date).
		First(&model.Salary{})

	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, db.Error
	}

	return true, nil // salary exists
}

func (sr *SalaryRepository) GetByID(id int) (*model.Salary, error) {
	salary := &model.Salary{}
	db := sr.db.Table(salaryTName).
		Preload("User").
		Preload("Group").
		Where("id = ?", id).
		First(salary)

	if db.Error != nil {
		return nil, db.Error
	}

	return salary, nil
}

func (sr *SalaryRepository) Update(salary *model.Salary) error {
	db := sr.db.Table(salaryTName).Save(salary)
	if db.Error != nil {
		return db.Error
	}

	return nil
}
