package app

import (
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
)

// SyncBouquetStockManually is the business logic method for syncing bouquet stock
// This method contains NO HTTP dependencies and can be called directly from cron jobs
func (m *Manager) SyncBouquetStockManually() error {
	// get bit client id from setting model
	setting, err := m.settingRemoteRepo.GetByID(1)
	if err != nil {
		return fmt.Errorf("failed to retrieve setting: %w", err)
	}

	BitClientID := setting.ClientID

	// get bouquets_id by BitClientID
	bouquets, err := m.bouquetRepo.GetByClientID(BitClientID)
	if err != nil {
		return fmt.Errorf("error retrieving bouquets: %w", err)
	}

	// Sync bouquets
	for _, bouquet := range bouquets {
		minAvailable := math.MaxInt32
		for _, goodItem := range bouquet.BouquetGoods {
			good := goodItem.Good
			if good.Stock > 0 && goodItem.Count > 0 {
				available := int(good.Stock / goodItem.Count)
				if available < minAvailable {
					minAvailable = available
				}
			} else {
				// If stock is 0 or count is 0, treat as 0 availability
				minAvailable = 0
				break
			}
		}

		if minAvailable == math.MaxInt32 {
			minAvailable = 0
		}

		if bouquet.BouquetSync == nil {
			log.Warnf("bouquet %d has no sync info, skipping update", bouquet.ID)
			continue
		}

		bitElementID := bouquet.BouquetSync.BitElementID
		if err := m.updateManualSyncToB24(bitElementID, minAvailable); err != nil {
			log.Errorf("failed to update Bitrix for bouquet %d: %v", bouquet.ID, err)
		}

		// sync goods in bit24
		if len(bouquet.BouquetGoods) > 0 {
			table := m.buildBouquetGoodsTable(bouquet.BouquetGoods)
			if err := m.addGoodsTableToB24(bitElementID, table); err != nil {
				log.Errorf("failed to update Bitrix for details %d: %v", bouquet.ID, err)
			}
		}
	}

	// Sync all goods quantity to B24 (fetch goods with bit_element_id != 0)
	goods, err := m.goodRepo.GetAllWithBitElementID()
	if err != nil {
		log.Errorf("failed to fetch goods with bit_element_id: %v", err)
	} else {
		for _, good := range goods {
			// Calculate available quantity based on stock
			var quantity int
			if good.Stock > 0 {
				quantity = int(good.Stock)
			} else {
				// If stock is 0 or negative, set quantity to 0
				quantity = 0
			}

			// Update goods quantity in B24
			if err := m.updateManualSyncToB24(good.BitElementID, quantity); err != nil {
				log.Errorf("failed to update goods quantity for bit_element_id %d: %v", good.BitElementID, err)
			}
		}
	}

	return nil
}

// buildBouquetGoodsTable creates an HTML table for bouquet goods
func (m *Manager) buildBouquetGoodsTable(bouquetGoods interface{}) string {
	var table string

	table += `<div style="border: 1px solid #e5e5e5; border-radius: 5px; overflow: hidden;">`
	table += `<table style="width: 100%; border-collapse: separate; border-spacing: 0;">`
	table += `<tbody>`

	// Type assertion to handle the bouquet goods
	if goods, ok := bouquetGoods.([]interface{}); ok {
		for i, item := range goods {
			// This is a simplified version - adjust based on your actual data structure
			borderBottom := `border-bottom: 1px solid #e5e5e5;`
			if i == len(goods)-1 {
				borderBottom = `` // remove border for last row
			}

			table += fmt.Sprintf(
				`<tr>
					<td style="padding: 8px 12px; %s color: #b3d265;">%v</td>
					<td style="padding: 8px 12px; %s color: #b3d265;">%v</td>
				</tr>`,
				borderBottom, item,
				borderBottom, item,
			)
		}
	}

	table += `</tbody></table></div>`
	return table
}

// BouquetManualSync is the HTTP handler that calls the business logic
func (m *Manager) BouquetManualSync() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		if err := m.SyncBouquetStockManually(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, map[string]string{"status": "synced"})
	}
}

func (m *Manager) updateManualSyncToB24(bitElementID, available int) error {
	// Connect to the Bit24 table
	db, err := m.B24Connect()
	if err != nil {
		return fmt.Errorf("failed to connect to B24 database: %v", err)
	}
	defer db.Close()

	query := "UPDATE b_catalog_product SET QUANTITY = ? WHERE ID = ?"
	_, err = db.Exec(query, available, bitElementID)
	if err != nil {
		return fmt.Errorf("failed to update the bouquets: %v", err)
	}
	return nil
}

func (m *Manager) addGoodsTableToB24(bitElementID int, table string) error {
	// Connect to the Bit24 table
	db, err := m.B24Connect()
	if err != nil {
		return fmt.Errorf("failed to connect to B24 database: %v", err)
	}
	defer db.Close()
	// get details_text in b_iblock_element table
	query := "SELECT DETAIL_TEXT FROM b_iblock_element WHERE ID = ?"
	var detail string
	err = db.QueryRow(query, bitElementID).Scan(&detail)
	if err != nil {
		return fmt.Errorf("failed to get element data %v", err)
	}
	// replace table tag
	re := regexp.MustCompile(`(?s)<div[^>]*>\s*<table.*?</table>\s*</div>`)
	cleanText := re.ReplaceAllString(detail, "")
	finalText := table + "\n" + strings.TrimSpace(cleanText)

	// update cleantext to b_iblock_element by id
	query = "UPDATE b_iblock_element SET DETAIL_TEXT_TYPE='html', DETAIL_TEXT = ? WHERE ID = ?"
	_, err = db.Exec(query, finalText, bitElementID)
	if err != nil {
		return fmt.Errorf("failed to update the bouquets: %v", err)
	}
	return nil
}
