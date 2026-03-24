package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/middleware"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

type StoreCreateReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedBy   int    `json:"created_by"`
}

type StoreUpdateReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedBy   int    `json:"created_by"`
}

// StoreList
// @Tags payment-types
// @Description payment-types list
// @Produce  json
// @Success 200 {object} []model.Store
// @Router /store [get]
// @Security     ApiKeyAuth
func (m *Manager) StoreList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		store, err := m.storeRepo.GetStoreList()
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, store)
	}
}

func (m *Manager) StoreCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &StoreCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("err create purchase"), http.StatusInternalServerError)
			return
		}

		// get logged in user id
		currentUserLogin := request.Context().Value(middleware.UserLoginKeyCtx)
		user, err := m.userRepo.GetByLogin(fmt.Sprintf("%s", currentUserLogin))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error user not found"), http.StatusNotFound)
				return
			}
			log.Errorf("err %v", err)
			m.jsonResponseError(writer, errors.New("error get user"), http.StatusInternalServerError)
			return
		}

		store := &model.Store{
			Name:        req.Name,
			Description: req.Description,
			CreatedBy:   user.ID,
		}

		// create date to store table
		createStore, err := m.storeRepo.Create(store)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, createStore)
	}
}

func (m *Manager) StoreUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		storeID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		// get store data by id
		store, err := m.storeRepo.GetByID(storeID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		// get logged in user id
		currentUserLogin := request.Context().Value(middleware.UserLoginKeyCtx)
		user, err := m.userRepo.GetByLogin(fmt.Sprintf("%s", currentUserLogin))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error user not found"), http.StatusNotFound)
				return
			}
			log.Errorf("err %v", err)
			m.jsonResponseError(writer, errors.New("error get user"), http.StatusInternalServerError)
			return
		}

		// get request param
		req := &StoreUpdateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		// update data by param
		store.Name = req.Name
		store.Description = req.Description
		store.CreatedBy = user.ID

		// update data by id
		if err := m.storeRepo.Update(store); err != nil {
			log.Errorf("err update client %v", err)
			m.jsonResponseError(writer, errors.New("err update client"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, store)
	}
}
