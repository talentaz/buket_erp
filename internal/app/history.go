package app

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

// OrderHistoryGet
// @Tags orders
// @Description order get
// @Produce  json
// @Param id path int true "order id"
// @Success 200 {object} adapter.Order
// @Router /orders/{id} [get]
// @Security     ApiKeyAuth
func (m *Manager) HistoryGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		orderID, _ := strconv.Atoi(request.URL.Query().Get("id"))
		tName := request.URL.Query().Get("type")
		orderHistory, err := m.historyRepo.GetByID(orderID, tName)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
				return
			}

			m.jsonResponseError(writer, errors.New("error get history"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, orderHistory)
	}
}

func (m *Manager) ChangeClientofBouquet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tName := request.URL.Query().Get("type")
		contents := request.URL.Query().Get("contents")
		Histories, err := m.historyRepo.GetList(tName, contents)

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
				return
			}

			m.jsonResponseError(writer, errors.New("error get history"), http.StatusInternalServerError)
			return
		}

		var clients []*model.Client
		for _, history := range Histories {
			content := history.ChangeContents
			if strings.Contains(content, "Courier(") {
				start := strings.Index(content, "Courier(") + len("Courier(")
				end := strings.Index(content[start:], " to ")
				if end != -1 {
					extracted := content[start : start+end]

					// client, err := m.clientRepo.GetByName(extracted)
					client, err := m.clientRepo.GetByName(extracted)
					if errors.Is(err, gorm.ErrRecordNotFound) {
						m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
						return
					}
					if err != nil {
						// Handle error (e.g., log it, skip this entry, etc.)
						continue
					}

					if err := m.bouquetRepo.UpdateClientID(history.BizID, client.ID); err != nil {
						log.Errorf("err update good %v", err)
						m.jsonResponseError(writer, errors.New("error update bouquets"), http.StatusInternalServerError)
						return
					}

					clients = append(clients, client)
				}
			}
		}

		m.jsonResponse(writer, http.StatusOK, clients)
	}
}
