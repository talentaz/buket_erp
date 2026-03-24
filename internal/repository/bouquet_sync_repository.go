package repository

import (
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const bouquetSyncTName = "bouquet_syncs"

type BouquetSyncRepository struct {
	db *gorm.DB
}

func NewBouquetSyncRepo(db *gorm.DB) *BouquetSyncRepository {
	return &BouquetSyncRepository{db: db}
}

func (bsr *BouquetSyncRepository) Create(bouquetSync *model.BouquetSync) error {

	db := bsr.db.Table(bouquetSyncTName).Create(bouquetSync)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (bsr *BouquetSyncRepository) Update(bouquetSync *model.BouquetSync) error {

	db := bsr.db.Table(bouquetSyncTName).
		Save(bouquetSync)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

// check bit_element_id
func (bsr *BouquetSyncRepository) IsBitElementIDUnique(b24Id, excludeID int) (bool, error) {
	var count int64
	db := bsr.db.Table(bouquetSyncTName).
		Where("bit_element_id = ? AND bouquet_id != ?", b24Id, excludeID).
		Count(&count)

	return count == 0, db.Error
}

func (bsr *BouquetSyncRepository) CountActive() (int, error) {
	var count int64
	db := bsr.db.Table(bouquetSyncTName).
		Where("sync_is_active = true AND bit_element_id > 0").
		Count(&count)
	if db.Error != nil {
		return 0, db.Error
	}
	return int(count), nil
}

func (bsr *BouquetSyncRepository) ListActive(limit, offset int) ([]*model.BouquetSync, error) {
	var items []*model.BouquetSync
	db := bsr.db.Table(bouquetSyncTName).
		Where("sync_is_active = true AND bit_element_id > 0").
		Order("id asc").
		Limit(limit).
		Offset(offset).
		Find(&items)
	if db.Error != nil {
		return nil, db.Error
	}
	return items, nil
}
