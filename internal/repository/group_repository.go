package repository

import (
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const groupTName = "groups"

type GroupRepository struct {
	db *gorm.DB
}

func NewGroupRepo(db *gorm.DB) *GroupRepository {
	return &GroupRepository{db: db}
}

func (gr *GroupRepository) Create(group *model.Group) (*model.Group, error) {
	db := gr.db.Table(groupTName).Create(group)
	if db.Error != nil {
		return nil, db.Error
	}

	return group, nil
}

func (gr *GroupRepository) GetByID(id int) (*model.Group, error) {
	group := &model.Group{}
	db := gr.db.Table(groupTName).
		Where("id = ?", id).
		First(group)

	if db.Error != nil {
		return nil, db.Error
	}

	return group, nil
}

func (gr *GroupRepository) List() ([]*model.Group, error) {
	db := gr.db.Table(groupTName).Limit(entityLimit)

	var groups []*model.Group
	db = db.Find(&groups)
	if db.Error != nil {
		return nil, db.Error
	}

	return groups, nil
}

func (gr *GroupRepository) Update(group *model.Group) error {
	db := gr.db.Table(groupTName).Save(group)
	if db.Error != nil {
		return db.Error
	}

	return nil
}
