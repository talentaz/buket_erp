package app

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

// BouquetGet
// @Tags bouquets
// @Description bouquets by id
// @Produce  json
// @Param id path int true "bouquet id"
// @Success 200 {object} Bouquet
// @Router /bouquets/{id} [get]
// @Security     ApiKeyAuth
func (m *Manager) BouquetGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		bouquetID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		bouquet, err := m.bouquetRepo.GetByID(bouquetID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
				return
			}

			m.jsonResponseError(writer, errors.New("error get bouquet"), http.StatusInternalServerError)
			return
		}

		// Collect all goods with null names and valid BitElementID
		goodsToUpdate := make(map[int]*model.Good)
		for _, bouquetGood := range bouquet.BouquetGoods {
			if bouquetGood.Good != nil && bouquetGood.Good.Name == "" && bouquetGood.Good.BitElementID != 0 {
				goodsToUpdate[bouquetGood.Good.BitElementID] = bouquetGood.Good
			}
		}

		// Fetch names from B24 for all goods at once
		for bitElementID, good := range goodsToUpdate {
			name, err := m.B24GetNameByID(bitElementID)
			if err != nil {
				log.Errorf("err getting name for bit_element_id %d: %v", bitElementID, err)
			}
			good.Name = name
		}

		m.jsonResponse(writer, http.StatusOK, bouquet)
	}
}
