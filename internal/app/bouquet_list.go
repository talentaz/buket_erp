package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
)

// BouquetList
// @Tags bouquets
// @Description bouquets list
// @Produce  json
// @Param page path int false "page number"
// @Param page_limit path int false "page items limit"
// @Param start_date path int false "start date format: 2006-01-02"
// @Param end_date path int false "end date format: 2006-01-02"
// @Param manager_id path int false "manger id "
// @Param client_id path int false "client id "
// @Success 200 {object} []Payment
// @Router /bouquets [get]
// @Security     ApiKeyAuth
func (m *Manager) BouquetList() httprouter.Handle {
	// TODO
	// @Param payment_type_id path int false "payment type id "
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		page, _ := strconv.Atoi(request.URL.Query().Get("page"))
		pageLimit, _ := strconv.Atoi(request.URL.Query().Get("page_limit"))
		clientID, _ := strconv.Atoi(request.URL.Query().Get("client_id"))
		managerID, _ := strconv.Atoi(request.URL.Query().Get("manager_id"))
		paymentTypeID, _ := strconv.Atoi(request.URL.Query().Get("payment_type_id"))
		StoreID, _ := strconv.Atoi(request.URL.Query().Get("store_id"))

		filter := &repository.BouquetListFilter{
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
		if managerID > 0 {
			filter.ManagerID = managerID
		}
		if StoreID > 0 {
			filter.StoreID = StoreID
		}
		if paymentTypeID > 0 {
			filter.PaymentTypeID = paymentTypeID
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

		if paymentTypeID != 0 {
			filter.PaymentTypeID = paymentTypeID
		}

		var orderBy []repository.OrderByCriteria
		orderByJSON := request.URL.Query().Get("order_by")

		if orderByJSON != "" {
			// Parse the JSON object
			var orderByMap map[string]string
			if err := json.Unmarshal([]byte(orderByJSON), &orderByMap); err != nil {
				log.Errorf("error parsing order_by JSON: %v", err)
				m.jsonResponseError(writer, errors.New("error parsing order_by JSON"), http.StatusBadRequest)
				return
			}

			// Convert the map to OrderByCriteria
			for field, orderType := range orderByMap {
				orderBy = append(orderBy, repository.OrderByCriteria{Field: field, Type: orderType})
			}
		}

		bouquets, err := m.bouquetRepo.List(filter, orderBy)
		if err != nil {
			log.Errorf("err get bouquet list %v", err)
			m.jsonResponseError(writer, errors.New("err get list bouquets"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, bouquets)
	}
}
