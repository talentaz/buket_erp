package repository

import (
	"fmt"
	"strings"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const userTName = "users"

type UserListFilter struct {
	Limit   int
	Page    int
	GroupID int
	Search  string
	Active  bool
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (ur *UserRepository) Create(user *model.User) (*model.User, error) {
	db := ur.db.Table(userTName).Create(user)
	if db.Error != nil {
		return nil, db.Error
	}

	return user, nil
}

func (ur *UserRepository) GetByLogin(login string) (*model.User, error) {
	user := &model.User{}
	db := ur.db.Table(userTName).
		Preload("Group").
		Where("login = ?", login).
		First(user)

	if db.Error != nil {
		return nil, db.Error
	}

	return user, nil
}

func (ur *UserRepository) GetByID(id int) (*model.User, error) {
	user := &model.User{}
	db := ur.db.Table(userTName).
		Preload("Group").
		Where("id = ?", id).
		First(user)

	if db.Error != nil {
		return nil, db.Error
	}

	return user, nil
}

func (ur *UserRepository) List(filter *UserListFilter, orderBy []OrderByCriteria) ([]*model.User, error) {
	db := ur.db.Table(userTName).Limit(entityLimit)

	db.Limit(filter.Limit)
	offset := (filter.Limit * filter.Page) - filter.Limit

	if filter.Page > 1 && offset >= 0 {
		db.Offset(offset)
	}

	if filter.GroupID != 0 {
		db.Where("group_id = ?", filter.GroupID)
	}

	if filter.Active {
		db.Where("active = ?", filter.Active)
	}

	if filter.Search != "" {
		search := fmt.Sprintf("%%%s%%", strings.ToLower(filter.Search))
		db.Where("LOWER(name) LIKE ? OR LOWER(login) LIKE ?", search, search)

	}
	if len(orderBy) > 0 {
		for _, criteria := range orderBy {
			switch criteria.Type {
			case "asc_nulls_last":
				db.Order(criteria.Field + " ASC NULLS LAST")
			case "desc_nulls_last":
				db.Order(criteria.Field + " DESC NULLS LAST")
			default:
				db.Order(criteria.Field + " DESC")
			}
		}
	} else {
		db.Order("id DESC")
	}

	var users []*model.User
	db = db.Preload("Group").Find(&users)
	if db.Error != nil {
		return nil, db.Error
	}

	return users, nil
}

func (ur *UserRepository) Update(user *model.User) error {
	db := ur.db.Table(userTName).Save(user)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (ur *UserRepository) GetUsers() ([]*model.User, error) {
	var users []*model.User
	db := ur.db.Table(userTName).
		Preload("Group").
		Where("active = ?", true).
		Find(&users)
	if db.Error != nil {
		return nil, db.Error
	}

	return users, nil
}

func (ur *UserRepository) GetUser(id int) (*model.User, error) {
	user := &model.User{}
	db := ur.db.Table(userTName).
		Preload("Group").
		Where("id = ?", id).
		Where("active = ?", true).
		First(user)
	if db.Error != nil {
		return nil, db.Error
	}

	return user, nil
}

func (ur *UserRepository) GetCourier() ([]*model.Courier, error) {
	var couriers []*model.Courier
	db := ur.db.Table(userTName).
		Where("active = ?", true).
		Find(&couriers)

	db.Order("id desc")

	if db.Error != nil {
		return nil, db.Error
	}

	return couriers, nil
}

func (ur *UserRepository) GetUsersByGroupID(GroupID int) ([]*model.User, error) {
	var users []*model.User
	db := ur.db.Table(userTName).
		Where("group_id = ?", GroupID).
		Where("active = ?", true).
		Find(&users)
	if db.Error != nil {
		return nil, db.Error
	}

	return users, nil
}
