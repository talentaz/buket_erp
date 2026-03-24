package repository

import (
	"github.com/lib/pq"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const pagetTName = "pages"

type PageRepository struct {
	db *gorm.DB
}

func NewPageRepo(db *gorm.DB) *PageRepository {
	return &PageRepository{db: db}
}

func (pg *PageRepository) List() ([]*model.Page, error) {
	db := pg.db.Table(pagetTName)
	if db.Error != nil {
		return nil, db.Error
	}

	var page []*model.Page
	db = db.Find(&page)
	if db.Error != nil {
		return nil, db.Error
	}
	return page, nil
}

func (pg *PageRepository) Create(page *model.Page) (*model.Page, error) {
	db := pg.db.Table(pagetTName).Create(page)
	if db.Error != nil {
		return nil, db.Error
	}

	return page, nil
}

func (pg *PageRepository) GetByID(id int) (*model.Page, error) {
	page := &model.Page{}
	db := pg.db.Table(pagetTName).
		Where("id = ?", id).
		First(page)

	if db.Error != nil {
		return nil, db.Error
	}

	return page, nil
}

func (pg *PageRepository) Update(page *model.Page) error {
	db := pg.db.Table(pagetTName).Save(page)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (pg *PageRepository) GetByIDs(ids pq.Int64Array) ([]model.Page, error) {
	var pages []model.Page

	// Convert pq.Int64Array to a slice of int64
	idSlice := make([]int64, len(ids))
	copy(idSlice, ids) // Use copy to efficiently copy the elements

	db := pg.db.Table(pagetTName)
	db = db.Find(&pages, idSlice)
	if db.Error != nil {
		return nil, db.Error
	}

	return pages, nil
}
