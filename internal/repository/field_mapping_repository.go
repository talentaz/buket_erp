package repository

import (
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const fieldMappingTName = "field_mappings"

type FieldMappingRepository struct {
	db *gorm.DB
}

func NewFieldMappingRepo(db *gorm.DB) *FieldMappingRepository {
	return &FieldMappingRepository{db: db}
}

func (fm *FieldMappingRepository) GetFieldMappingList() ([]*model.FieldMapping, error) {
	db := fm.db.Table(fieldMappingTName)
	var fieldMapping []*model.FieldMapping
	db = db.Find(&fieldMapping)
	if db.Error != nil {
		return nil, db.Error
	}

	return fieldMapping, nil
}

func (fm *FieldMappingRepository) Create(fieldMapping *model.FieldMapping) (*model.FieldMapping, error) {
	db := fm.db.Table(fieldMappingTName).Create(fieldMapping)
	if db.Error != nil {
		return nil, db.Error
	}

	return fieldMapping, nil
}

func (fm *FieldMappingRepository) GetByID(id int) (*model.FieldMapping, error) {
	field := &model.FieldMapping{}
	db := fm.db.Table(fieldMappingTName).
		Where("id = ?", id).
		First(field)

	if db.Error != nil {
		return nil, db.Error
	}

	return field, nil
}

func (fm *FieldMappingRepository) Update(fieldMapping *model.FieldMapping) error {
	db := fm.db.Table(fieldMappingTName).Save(fieldMapping)
	if db.Error != nil {
		return db.Error
	}

	return nil
}
