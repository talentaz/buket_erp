package repository

import (
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const settingRemoteTName = "setting_remotes"

type SettingRemoteRepository struct {
	db *gorm.DB
}

func NewSettingRemoteRepo(db *gorm.DB) *SettingRemoteRepository {
	return &SettingRemoteRepository{db: db}
}

func (sr *SettingRemoteRepository) GetSettingRemoteList() ([]*model.SettingRemote, error) {
	db := sr.db.Table(settingRemoteTName).
		Preload("Client")
	var settingRemote []*model.SettingRemote
	db = db.Find(&settingRemote)
	if db.Error != nil {
		return nil, db.Error
	}

	return settingRemote, nil
}
func (sr *SettingRemoteRepository) GetSettingRemote(id int) (*model.SettingRemote, error) {
	db := sr.db.Table(settingRemoteTName).
		Preload("Client").
		Where("id", id)

	settingRemote := &model.SettingRemote{}
	db = db.Find(settingRemote)
	if db.Error != nil {
		return nil, db.Error
	}

	return settingRemote, nil
}

func (sr *SettingRemoteRepository) Create(settingRemote *model.SettingRemote) (*model.SettingRemote, error) {
	db := sr.db.Table(settingRemoteTName).Create(settingRemote)
	if db.Error != nil {
		return nil, db.Error
	}

	return settingRemote, nil
}

func (sr *SettingRemoteRepository) GetByID(id int) (*model.SettingRemote, error) {
	setting := &model.SettingRemote{}
	db := sr.db.Table(settingRemoteTName).
		Where("id = ?", id).
		First(setting)

	if db.Error != nil {
		return nil, db.Error
	}

	return setting, nil
}

func (sr *SettingRemoteRepository) Update(setting *model.SettingRemote) error {
	db := sr.db.Table(settingRemoteTName).Save(setting)
	if db.Error != nil {
		return db.Error
	}

	return nil
}
