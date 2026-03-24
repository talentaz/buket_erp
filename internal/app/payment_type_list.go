package app

import (
	"errors"
	"net/http"
	"strconv"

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
func (m *Manager) PaymentTypesList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		paymentTypes, err := m.paymentTypeRepo.List()
		if err != nil {
			log.Errorf("err get payment-types list %v", err)
			m.jsonResponseError(writer, errors.New("err get list payment-types "), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, paymentTypes)
	}
}

func (m *Manager) PaymentTypesByClientId() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		clientID, _ := strconv.Atoi(params.ByName("client_id"))

		paymentTypes, err := m.paymentTypeRepo.ListByClientID(clientID)
		if err != nil {
			log.Errorf("err get payment-types list %v", err)
			m.jsonResponseError(writer, errors.New("err get list payment-types "), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, paymentTypes)
	}
}
