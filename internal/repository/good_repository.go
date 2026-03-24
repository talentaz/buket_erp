package repository

import (
	"fmt"
	"strings"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const goodTName = "goods"

type GoodListFilter struct {
	Name    string
	Limit   int
	Page    int
	StoreID int
}

type GoodRepository struct {
	db *gorm.DB
}

func NewGoodRepo(db *gorm.DB) *GoodRepository {
	db.Transaction(func(tx *gorm.DB) error {

		return nil
	})

	return &GoodRepository{db: db}
}

func (gr *GoodRepository) Create(good *model.Good) (*model.Good, error) {
	db := gr.db.Table(goodTName).Create(good)
	if db.Error != nil {
		return nil, db.Error
	}

	return good, nil
}

func (gr *GoodRepository) Update(good *model.Good) error {

	db := gr.db.Table(goodTName).Save(good)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (gr *GoodRepository) UpdateGoods(goods []*model.Good) error {
	db := gr.db.Table(goodTName).Save(goods)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (gr *GoodRepository) List(filter *GoodListFilter) ([]*model.Good, error) {
	db := gr.db.Table(goodTName).
		Preload("Store").
		Where("is_deleted = ?", false).
		Order("sort_index DESC")
	// db.Limit(filter.Limit)
	// offset := (filter.Limit * filter.Page) - filter.Limit

	// if filter.Page > 1 && offset >= 0 {
	// 	db.Offset(offset)
	// }

	if filter.StoreID != 0 {
		db.Where("store_id = ?", filter.StoreID)
	}
	if filter.Name != "" {
		search := fmt.Sprintf("%%%s%%", strings.ToLower(filter.Name))
		db.Where("LOWER(name) LIKE ?", search)
	}
	var goods []*model.Good
	db = db.Find(&goods)
	if db.Error != nil {
		return nil, db.Error
	}

	return goods, nil
}

func (gr *GoodRepository) GetByID(id int) (*model.Good, error) {
	good := &model.Good{}
	db := gr.db.Table(goodTName).
		Where("id = ?", id).
		First(good)

	if db.Error != nil {
		return nil, db.Error
	}

	return good, nil
}

func (gr *GoodRepository) GetByIDs(ids []int) ([]*model.Good, error) {
	if len(ids) == 0 {
		return []*model.Good{}, nil
	}

	db := gr.db.Table(goodTName).Order("sort_index")

	var goods []*model.Good
	db = db.Find(&goods, ids)
	if db.Error != nil {
		return nil, db.Error
	}

	return goods, nil
}

func (or *GoodRepository) UpdateBitID(goodID int, bitElementID int) error {
	db := or.db.Table(goodTName).
		Where("id = ?", goodID).
		Update("bit_element_id", bitElementID)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (gr *GoodRepository) GetStockBalance() (float32, error) {
	var result struct {
		Total float32 `gorm:"column:total"`
	}

	err := gr.db.Table("goods").
		Select("SUM(price * stock) as total").
		Scan(&result).Error

	if err != nil {
		return 0, err
	}

	return result.Total, nil
}

func (gr *GoodRepository) GetByBitElementID(bitElementID int) (*model.Good, error) {
	good := &model.Good{}
	db := gr.db.Table(goodTName).
		Where("bit_element_id = ?", bitElementID).
		First(good)

	if db.Error != nil {
		return nil, db.Error
	}

	return good, nil
}

func (gr *GoodRepository) GetAllWithBitElementID() ([]*model.Good, error) {
	var goods []*model.Good
	db := gr.db.Table(goodTName).
		Where("bit_element_id != 0").
		Find(&goods)

	if db.Error != nil {
		return nil, db.Error
	}

	return goods, nil
}

func (gr *GoodRepository) SearchByName(search string) ([]*model.SearchGoods, error) {
	// Prepare the LIKE pattern
	keyWord := fmt.Sprintf("%%%s%%", strings.ToLower(search))

	// Raw SQL with source label
	query := `
		SELECT id, name, 'goods' AS source FROM goods WHERE LOWER(name) LIKE ?
		UNION
		SELECT bouquet_id as id , search_bouquet_name AS name, 'bouquets' AS source FROM bouquet_syncs WHERE LOWER(search_bouquet_name) LIKE ?
	`

	var results []*model.SearchGoods
	db := gr.db.Raw(query, keyWord, keyWord).Scan(&results)
	if db.Error != nil {
		return nil, db.Error
	}

	return results, nil
}
