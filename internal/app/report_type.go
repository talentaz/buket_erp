package app

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
)

func (m *Manager) ReportTypeList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		reportType, err := m.reportRepo.GetReportTypeList()
		if err != nil {
			log.Errorf("err get report tupe list %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, reportType)
	}
}
