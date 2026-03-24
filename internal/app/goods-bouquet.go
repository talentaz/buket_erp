package app

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (m *Manager) GoodsBouquetSearch() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		search := request.URL.Query().Get("name")
		// get goods data
		goods, err := m.goodRepo.SearchByName(search)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, goods)

	}
}
