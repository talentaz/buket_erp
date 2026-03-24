package app

import (
	"errors"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
)

// PaymentList
// @Tags payments
// @Description payments list
// @Produce  json
// @Param page path int false "page number"
// @Param page_limit path int false "page items limit"
// @Param payment_type_id path int false "payment type_id"
// @Param start_date path int false "start date format: 2006-01-02"
// @Param end_date path int false "end date format: 2006-01-02"
// @Param manager_id path int false "manger id "
// @Param client_id path int false "client id "
// @Success 200 {object} []Payment
// @Router /payments [get]
// @Security     ApiKeyAuth

func (m *Manager) PaymentCloseDay() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		filter := &repository.PaymentListFilter{}

		var startDate time.Time
		startDate, _ = time.Parse(layoutISO, request.URL.Query().Get("start_date"))
		if !startDate.IsZero() {
			filter.StartDate = startDate
		}

		var endDate time.Time
		endDate, _ = time.Parse(layoutISO, request.URL.Query().Get("end_date"))
		if !endDate.IsZero() {
			filter.EndDate = endDate
		}

		payments, err := m.paymentRepo.CloseOfPayment(filter)
		if err != nil {
			log.Errorf("err get payment list %v", err)
			m.jsonResponseError(writer, errors.New("err get list payment"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, payments)
	}
}
