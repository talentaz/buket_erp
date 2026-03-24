package app

import (
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
)

// PaymentTypesList
// @Tags payment-types
// @Description payment-types list
// @Produce  json
// @Success 200 {object} []model.PaymentType
// @Router /payment-types [get]
// @Security     ApiKeyAuth
func (m *Manager) BillHistoryList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		page, _ := strconv.Atoi(request.URL.Query().Get("page"))
		pageLimit, _ := strconv.Atoi(request.URL.Query().Get("page_limit"))
		clientID, _ := strconv.Atoi(request.URL.Query().Get("client_id"))

		filter := &repository.BillHistoryListFilter{
			Limit: 25,
			Page:  1,
		}

		if page > 1 {
			filter.Page = page
		}
		if pageLimit >= 1 {
			filter.Limit = pageLimit
		}
		if clientID > 0 {
			filter.ClientID = clientID
		}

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

		bill, err := m.billHistoryRepo.GetBillHistory(filter)
		if err != nil {
			log.Errorf("err get bill list %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, bill)
	}
}
