package app

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

type BouquetMultiPrint struct {
	BouquetIDs []int `json:"bouquet_ids"`
}

// BouquetGet
// @Tags bouquets
// @Description bouquets by id
// @Produce  json
// @Param id path int true "bouquet id"
// @Success 200 {object} Bouquet
// @Router /bouquets/{id} [get]
// @Security     ApiKeyAuth
func (m *Manager) BouquetMultiPrint() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		var req BouquetMultiPrint

		decoder := json.NewDecoder(request.Body)
		if err := decoder.Decode(&req); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}

		var bouquets []*Bouquet
		var modelBouquets []*model.Bouquet

		for _, bouquetID := range req.BouquetIDs {
			// Assuming you want to process each bouquet ID in the array
			bouquet, err := m.bouquetRepo.GetByID(bouquetID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
					return
				}

				m.jsonResponseError(writer, errors.New("error get bouquet"), http.StatusInternalServerError)
				return
			}

			modelBouquets = append(modelBouquets, bouquet)
		}

		// Collect all goods with null names and valid BitElementID from all bouquets
		goodsToUpdate := make(map[int]*model.Good)
		for _, bouquet := range modelBouquets {
			for _, bouquetGood := range bouquet.BouquetGoods {
				if bouquetGood.Good != nil && bouquetGood.Good.Name == "" && bouquetGood.Good.BitElementID != 0 {
					goodsToUpdate[bouquetGood.Good.BitElementID] = bouquetGood.Good
				}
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

		// Convert to JSON format
		for _, bouquet := range modelBouquets {
			bouquets = append(bouquets, BouquetToJSON(bouquet))
		}

		m.jsonResponse(writer, http.StatusOK, bouquets)
	}
}
