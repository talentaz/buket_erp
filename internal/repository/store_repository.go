package repository

import (
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const storeTName = "stores"

type StoreRepository struct {
	db *gorm.DB
}

func NewStoreRepo(db *gorm.DB) *StoreRepository {
	return &StoreRepository{db: db}
}

func (sr *StoreRepository) GetStoreList() ([]*model.Store, error) {
	db := sr.db.Table(storeTName)
	var store []*model.Store
	db = db.Find(&store)
	if db.Error != nil {
		return nil, db.Error
	}

	return store, nil
}

func (sr *StoreRepository) Create(store *model.Store) (*model.Store, error) {
	db := sr.db.Table(storeTName).Create(store)
	if db.Error != nil {
		return nil, db.Error
	}

	return store, nil
}

func (sr *StoreRepository) GetByID(id int) (*model.Store, error) {
	store := &model.Store{}
	db := sr.db.Table(storeTName).
		Where("id = ?", id).
		First(store)

	if db.Error != nil {
		return nil, db.Error
	}

	return store, nil
}

func (sr *StoreRepository) Update(store *model.Store) error {
	db := sr.db.Table(storeTName).Save(store)
	if db.Error != nil {
		return db.Error
	}

	return nil
}
