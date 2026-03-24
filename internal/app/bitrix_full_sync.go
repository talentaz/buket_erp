package app

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
)

type bitrixFullSyncState struct {
	GoodsIndex  int `json:"goods_index"`
	BouquetPage int `json:"bouquet_page"`
}

func loadBitrixFullSyncState() bitrixFullSyncState {
	state := bitrixFullSyncState{GoodsIndex: 0, BouquetPage: 1}
	path := filepath.Join("/root/fsongo/backups", "bitrix_full_sync_state.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return state
	}
	_ = json.Unmarshal(data, &state)
	if state.BouquetPage <= 0 {
		state.BouquetPage = 1
	}
	if state.GoodsIndex < 0 {
		state.GoodsIndex = 0
	}
	return state
}

func saveBitrixFullSyncState(state bitrixFullSyncState) {
	_ = os.MkdirAll("/root/fsongo/backups", 0o755)
	path := filepath.Join("/root/fsongo/backups", "bitrix_full_sync_state.json")
	if data, err := json.Marshal(state); err == nil {
		_ = os.WriteFile(path, data, 0o644)
	}
}

func (m *Manager) FullSyncToBitrix() (map[string]int, error) {
	result := map[string]int{
		"goods_total":     0,
		"goods_synced":    0,
		"bouquets_total":  0,
		"bouquets_synced": 0,
		"errors":          0,
	}

	state := loadBitrixFullSyncState()

	// GOODS batch
	goods, err := m.goodRepo.GetAllWithBitElementID()
	if err != nil {
		return result, err
	}
	result["goods_total"] = len(goods)
	maxGoods := 50
	if state.GoodsIndex >= len(goods) {
		state.GoodsIndex = 0
	}
	end := state.GoodsIndex + maxGoods
	if end > len(goods) {
		end = len(goods)
	}
	for i := state.GoodsIndex; i < end; i++ {
		good := goods[i]
		if !good.SyncIsActive || good.BitElementID == 0 {
			continue
		}
		if err := m.updateElementB24(good, good); err != nil {
			log.Errorf("full sync: failed good %d (bit %d): %v", good.ID, good.BitElementID, err)
			result["errors"]++
			continue
		}
		result["goods_synced"]++
	}
	if end >= len(goods) {
		state.GoodsIndex = 0
	} else {
		state.GoodsIndex = end
	}

	// BOUQUETS batch (only sync-active)
	limit := 200
	totalSync, err := m.bouquetSyncRepo.CountActive()
	if err != nil {
		return result, err
	}
	result["bouquets_total"] = totalSync
	page := state.BouquetPage
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit
	items, err := m.bouquetSyncRepo.ListActive(limit, offset)
	if err != nil {
		return result, err
	}
	if len(items) == 0 {
		state.BouquetPage = 1
	} else {
		for _, syncItem := range items {
			b, err := m.bouquetRepo.GetByID(syncItem.BouquetID)
			if err != nil {
				log.Errorf("full sync: failed bouquet %d: %v", syncItem.BouquetID, err)
				result["errors"]++
				continue
			}
			if err := m.updateBouquetB24(b, b); err != nil {
				log.Errorf("full sync: failed bouquet %d (bit %d): %v", b.ID, b.BouquetSync.BitElementID, err)
				result["errors"]++
				continue
			}
			result["bouquets_synced"]++
		}
		state.BouquetPage = page + 1
	}

	saveBitrixFullSyncState(state)
	result["goods_index"] = state.GoodsIndex
	result["bouquet_page"] = state.BouquetPage
	return result, nil
}

func (m *Manager) BitrixFullSync() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		res, err := m.FullSyncToBitrix()
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, res)
	}
}
