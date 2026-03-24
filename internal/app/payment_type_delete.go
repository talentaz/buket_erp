package app

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

// PaymentTypesUpdate
// @Tags payment-types
// @Description payment-type update
// @Param id path int true "id"
// @Param message body PaymentTypeUpdateReq true "Update payment-type req"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.PaymentType
// @Router /payment-types/{id} [delete]
// @Security     ApiKeyAuth
func (m *Manager) PaymentTypesDelete() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		paymentTypeID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value"), http.StatusBadRequest)
			return
		}

		err = m.paymentTypeRepo.DeleteByID(paymentTypeID)
		if err != nil {
			m.jsonResponseError(writer, errors.New("error delete paymentType"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, "Success")
	}
}
