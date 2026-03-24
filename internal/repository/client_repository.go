package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const clientTName = "clients"
const clienTypeTName = "client_types"

type ClientRepository struct {
	db *gorm.DB
}

type ClientListFilter struct {
	Limit        int
	Page         int
	ClientTypeID int
	PhoneOrName  string
	UserRole     string
}

func NewClientRepo(db *gorm.DB) *ClientRepository {
	return &ClientRepository{db: db}
}

func (cr *ClientRepository) Create(client *model.Client) (*model.Client, error) {
	db := cr.db.Table(clientTName).Create(client)
	if db.Error != nil {
		return nil, db.Error
	}

	return client, nil
}

func (cr *ClientRepository) List(filter *ClientListFilter, orderBy []OrderByCriteria) ([]*model.Client, error) {
	db := cr.db.Table(clientTName)

	db.Limit(filter.Limit)
	offset := (filter.Limit * filter.Page) - filter.Limit

	if filter.Page > 1 && offset >= 0 {
		db.Offset(offset)
	}

	if filter.ClientTypeID != 0 {
		db.Where("client_type_id = ?", filter.ClientTypeID)
	}

	if filter.PhoneOrName != "" {
		search := fmt.Sprintf("%%%s%%", strings.ToLower(filter.PhoneOrName))
		db.Where("LOWER(phone) LIKE ? OR LOWER(name) LIKE ?", search, search)
	}

	if filter.UserRole != "" && filter.UserRole == "admin" {
		// db.Where("is_deleted = ?")
	} else {
		db.Where("is_deleted = false")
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

	var clients []*model.Client
	db = db.Find(&clients)
	if db.Error != nil {
		return nil, db.Error
	}

	return clients, nil
}

func (cr *ClientRepository) GetByID(id int) (*model.Client, error) {
	client := &model.Client{}
	db := cr.db.Table(clientTName).
		Where("id = ?", id).
		First(client)

	if db.Error != nil {
		return nil, db.Error
	}

	return client, nil
}

func (cr *ClientRepository) GetClientType(ClientTypeID int) (*model.Client, error) {
	client := &model.Client{}
	db := cr.db.Table(clientTName).
		Where("client_type_id = ?", ClientTypeID).
		First(client)

	if db.Error != nil {
		return nil, db.Error
	}

	return client, nil
}

func (cr *ClientRepository) Update(client *model.Client) error {
	db := cr.db.Table(clientTName).Save(client)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (cr *ClientRepository) Delete(client *model.Client) error {
	db := cr.db.Table(clientTName).Delete(client)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (cr *ClientRepository) UpdateClientBalance(client *model.Client) error {
	db := cr.db.Table(clientTName).Save(client)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (cr *ClientRepository) ExistsByBID(id int) (bool, error) {
	db := cr.db.Table(clientTName).
		Where("b_client_id = ?", id).
		First(&model.Client{})

	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return false, nil // Client does not exist
		}
		return false, db.Error // Other database error
	}

	return true, nil // Client exists
}

func (cr *ClientRepository) ExistByPhoneNumber(RegPhone sql.NullString, phone string) (model.Client, error) {
	var client model.Client

	// First query: phone like
	if err := cr.db.Table(clientTName).
		Select("id").
		Where("phone LIKE ?", "%"+phone+"%").
		First(&client).Error; err == nil {
		// Client found, now update the phone number
		if RegPhone.Valid {
			if err := cr.db.Table(clientTName).
				Where("id = ?", client.ID).
				Update("phone", RegPhone.String).Error; err != nil {
				return model.Client{}, fmt.Errorf("failed to update phone number: %w", err)
			}
		}
		return client, nil // Client found by phone like query
	} else if err != gorm.ErrRecordNotFound {
		return model.Client{}, fmt.Errorf("failed to query client by phone like: %w", err)
	}

	if RegPhone.String != "" {
		// Second query: replace RegPhone
		if err := cr.db.Table(clientTName).
			Select("id").
			Where("REPLACE(phone, '+', '') = ?", RegPhone.String).
			First(&client).Error; err == nil {
			return client, nil // Client found by RegPhone query
		} else if err != gorm.ErrRecordNotFound {
			return model.Client{}, fmt.Errorf("failed to query client by RegPhone: %w", err)
		}
	}

	// No client found
	return model.Client{}, nil
}

func (cr *ClientRepository) ClientTypeList() ([]*model.ClientType, error) {
	db := cr.db.Table(clienTypeTName).
		Order("id asc")
	var clientType []*model.ClientType
	db = db.Find(&clientType)
	if db.Error != nil {
		return nil, db.Error
	}

	return clientType, nil
}

func (cr *ClientRepository) GetByName(name string) (*model.Client, error) {
	client := &model.Client{}
	db := cr.db.Table(clientTName).
		Where("name = ?", name).
		First(client)

	if db.Error != nil {
		return nil, db.Error
	}

	return client, nil
}
