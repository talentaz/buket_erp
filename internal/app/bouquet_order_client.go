package app

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	// "gitlab.com/mgpapikyan/fsongo/internal/app/adapter"
)

// BouquetGet
// @Tags bouquets
// @Description bouquets by id
// @Produce  json
// @Param id path int true "bouquet id"
// @Success 200 {object} Bouquet
// @Router /bouquets/{id} [get]
// @Security     ApiKeyAuth
func (m *Manager) BouquetOrderClientGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		clientID, _ := strconv.Atoi(request.URL.Query().Get("client_id"))
		orders, err := m.orderRepo.OrderClientGet(clientID)
		if err != nil {
			log.Errorf("err get list order %v", err)
			m.jsonResponseError(writer, errors.New("err get list order"), http.StatusInternalServerError)
			return
		}

		// ordersResp := make([]*adapter.Order, 0, len(orders))
		// for _, o := range orders {
		// 	ordersResp = append(ordersResp, adapter.OrderToJSON(o))
		// }

		m.jsonResponse(writer, http.StatusOK, orders)
	}
}
