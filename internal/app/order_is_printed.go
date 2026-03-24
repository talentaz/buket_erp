package app

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
)

type OrderIsPrintedReq struct {
	OrderIDs []int `json:"order_ids"`
}

// OrderIsPrinted
// @Tags orders
// @Description order is print
// @Param message body OrderIsPrintedReq true "print orders"
// @Accept  json
// @Produce  json
// @Success 200 {object} []adapter.Order
// @Router /orders-print [post]
// @Security     ApiKeyAuth
func (m *Manager) OrderIsPrinted() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &OrderIsPrintedReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, errors.New("err order is print"), http.StatusBadRequest)
			return
		}

		orderIDs := req.OrderIDs
		ordersResp, err := m.orderRepo.UpdateIsPrintedStatus(orderIDs)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, ordersResp)
	}
}
