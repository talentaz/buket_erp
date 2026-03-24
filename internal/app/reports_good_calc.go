package app

import (
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
)

func (m *Manager) ReportsGoodCalc() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		reportTypeID, _ := strconv.Atoi(request.URL.Query().Get("report_type_id"))

		filter := repository.ReportFilter{
			ReportTypeID: 1, // report type is good
		}

		if reportTypeID > 1 {
			filter.ReportTypeID = reportTypeID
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

		reports, err := m.reportRepo.GetReports(filter) // Pass the address of the filter
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, reports)
	}
}

func (m *Manager) ReportsGoods() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		reportTypeID, _ := strconv.Atoi(request.URL.Query().Get("report_type_id"))
		GoodsID, _ := strconv.Atoi(request.URL.Query().Get("goods_id"))

		filter := repository.GoodsReportFilter{
			ReportTypeID: 1, // report type is good
			GoodsID:      0,
		}

		if GoodsID > 0 {
			filter.GoodsID = GoodsID
		}

		if reportTypeID > 1 {
			filter.ReportTypeID = reportTypeID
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

		if filter.ReportTypeID == 1 { // bouquets report
			reports, err := m.reportRepo.BouquetsReport(filter)
			if err != nil {
				http.Error(writer, err.Error(), http.StatusInternalServerError)
				return
			}
			m.jsonResponse(writer, http.StatusOK, reports)
		} else { // order reports
			reports, err := m.reportRepo.OrderReport(filter)
			if err != nil {
				http.Error(writer, err.Error(), http.StatusInternalServerError)
				return
			}
			m.jsonResponse(writer, http.StatusOK, reports)
		}
	}
}
