package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strconv"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

type FieldMappingCreateReq struct {
	MappingField string `json:"mapping_field"`
	SyncCode     string `json:"sync_code"`
	StoreID      int    `json:"store_id"`
}

func (m *Manager) GetFieldMappingList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		fieldMapping, err := m.fieldMappingRepo.GetFieldMappingList()
		if err != nil {
			log.Errorf("err get setting remote list %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, fieldMapping)
	}
}

func (m *Manager) FieldMappingCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &FieldMappingCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("err create setting remote"), http.StatusInternalServerError)
			return
		}

		fieldMapping := &model.FieldMapping{
			MappingField: req.MappingField,
			SyncCode:     req.SyncCode,
			StoreID:      req.StoreID,
		}

		// create date to setting_remote table
		createFieldMapping, err := m.fieldMappingRepo.Create(fieldMapping)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, createFieldMapping)
	}
}

func (m *Manager) FieldMappingUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		ID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		// get store data by id
		fieldMapping, err := m.fieldMappingRepo.GetByID(ID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		// get request param
		req := &FieldMappingCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		// update data by param
		fieldMapping.MappingField = req.MappingField
		fieldMapping.SyncCode = req.SyncCode
		fieldMapping.StoreID = req.StoreID

		// update data by id
		if err := m.fieldMappingRepo.Update(fieldMapping); err != nil {
			log.Errorf("err update field mapping %v", err)
			m.jsonResponseError(writer, errors.New("err update field mapping"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, fieldMapping)
	}
}

func (m *Manager) GetFieldMapping() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		ID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		// get store data by id
		fieldMapping, err := m.fieldMappingRepo.GetByID(ID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, fieldMapping)
	}
}

func (m *Manager) GetOrderField() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		orderModel := []string{
			"OrderSourceIDs",
			"DeliveryTypeID",
			"OrderStatusID",
			"Cost",
			"PrePayment",
			"AlreadyPaid",
			"ClientID",
			"Comment",
			"CreatedAt",
			"Date",
			"DeliveryTime",
			"TimesOfDay",
			"Incognito",
			"IsRecipientClient",
			"DeliveryCost",
			"Coordinates",
			"Address",
			"AddresseePhone",
			"AddresseeName",
			"Entrance",
			"Flat",
			"Floor",
		}
		// fieldNames := GetFieldNames(*orderModel)
		m.jsonResponse(writer, http.StatusOK, orderModel)
	}
}

func (m *Manager) GetB24Field() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		b24Field := []string{
			"Paid",
			"StatusID",
			"AllowDelivery",
			"PriceDelivery",
			"Price",
			"UserID",
			"Name",
			"LastName",
			"Active",
			"Phone",
			"BirthDay",
			"DateInsert",
		}
		m.jsonResponse(writer, http.StatusOK, b24Field)
	}
}

func GetFieldNames(v interface{}) []string {
	var fieldNames []string
	val := reflect.ValueOf(v)
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		fieldNames = append(fieldNames, typ.Field(i).Name)
	}

	return fieldNames
}
