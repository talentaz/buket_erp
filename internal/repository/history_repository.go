package repository

import (
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const historyTName = "change_history"

type HistoryRepository struct {
	db *gorm.DB
}

func NewHistoryRepo(db *gorm.DB) *HistoryRepository {
	return &HistoryRepository{db: db}
}

func (hr *HistoryRepository) GetByID(id int, TName string) ([]*model.UserOrderHistory, error) {
	var histories []*model.UserOrderHistory
	db := hr.db.Table(historyTName).
		Where("biz_id = ?", id).
		Where("type = ?", TName).
		Joins("INNER JOIN users ON change_history.updated_by = users.id").
		Select("change_history.*, users.name AS updated_by_name").
		Order("change_history.id DESC").
		Find(&histories)

	if db.Error != nil {
		return nil, db.Error
	}

	return histories, nil
}

func (hr *HistoryRepository) CreateChangeHistory(changeHistory *model.ChangeHistory) error {
	db := hr.db.Table(historyTName).Create(changeHistory)
	if db.Error != nil {
		return db.Error
	}
	return nil
}

func (hr *HistoryRepository) GetList(TName string, contents string) ([]*model.UserOrderHistory, error) {
	var histories []*model.UserOrderHistory
	db := hr.db.Table(historyTName).
		Where("type = ?", TName).
		Where("change_contents LIKE ?", "%"+contents+"%").
		Joins("INNER JOIN users ON change_history.updated_by = users.id").
		Select("change_history.*, users.name AS updated_by_name").
		Find(&histories)

	if db.Error != nil {
		return nil, db.Error
	}

	return histories, nil
}
