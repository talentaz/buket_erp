package app

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
)

// PaymentTypesList
// @Tags payment-types
// @Description payment-types list
// @Produce  json
// @Success 200 {object} []model.PaymentType
// @Router /payment-types [get]
// @Security     ApiKeyAuth
func (m *Manager) CourierList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		couriers, err := m.userRepo.GetCourier()
		if err != nil {
			log.Errorf("err get couriers list %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, couriers)
	}
}
