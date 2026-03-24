package app

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"gorm.io/gorm"
)

// OrderGet
// @Tags orders
// @Description order get
// @Produce  json
// @Param id path int true "order id"
// @Success 200 {object} adapter.Order
// @Router /orders/{id} [get]
// @Security     ApiKeyAuth
func (m *Manager) OrderGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		orderID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		order, err := m.orderRepo.GetByID(orderID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
				return
			}

			m.jsonResponseError(writer, errors.New("error get order"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, order)
	}
}
