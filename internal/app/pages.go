package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

type PageCreateReq struct {
	Name   string `json:"name"`
	Url    string `json:"url"`
	Active bool   `json:"active"`
}

type PageUpdateReq struct {
	Name   *string `json:"name"`
	Url    *string `json:"url"`
	Active *bool   `json:"active"`
}

// pageCreate
// @Tags pages
// @Description purchase create
// @Param message body PurchaseCreateReq true "Create purchase"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.Purchase
// @Router /pages [post]
// @Security     ApiKeyAuth
//
//nolint:funlen,gocyclo
func (m *Manager) PageList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()

		page, err := m.pageRepo.List()
		if err != nil {
			log.Errorf("err get list client %v", err)
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, page)
	}
}

func (m *Manager) PageCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		tx := m.factory.Tx()
		pageCreateReq := &PageCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(pageCreateReq); err != nil {
			m.jsonResponseError(writer, errors.New("err create client"), http.StatusBadRequest)
			return
		}

		page, err := m.pageRepo.Create(&model.Page{
			Name:   pageCreateReq.Name,
			Url:    pageCreateReq.Url,
			Active: pageCreateReq.Active,
		})
		if err != nil {
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, page)
	}
}

func (m *Manager) PageGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		pageID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		page, err := m.pageRepo.GetByID(pageID)
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		m.jsonResponse(writer, http.StatusOK, page)
	}
}

func (m *Manager) PageUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		pageID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		tx := m.factory.Tx()

		page, err := m.pageRepo.GetByID(pageID)
		if err != nil {
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		req := &PageUpdateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		fillUpdatePageRequest(req, page)

		if err := m.pageRepo.Update(page); err != nil {
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, page)
	}
}

func fillUpdatePageRequest(req *PageUpdateReq, page *model.Page) {
	if req.Name != nil {
		page.Name = *req.Name
	}

	if req.Url != nil {
		page.Url = *req.Url
	}

	if req.Active != nil {
		page.Active = *req.Active
	}
}
