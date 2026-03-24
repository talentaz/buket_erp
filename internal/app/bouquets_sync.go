package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/lib/pq"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
)

type BouquetSync struct {
	ID                   int           `gorm:"primary_key" json:"id"`
	BouquetID            int           `gorm:"foreignkey:bouquet_id;references:id" json:"bouquet_id"`
	BitElementID         int           `json:"bit_element_id"`
	BitCategoryID        pq.Int64Array `gorm:"type:int64[]" json:"bit_category_id"`
	SyncIsActive         bool          `json:"sync_is_active"`
	Sort                 int           `json:"sort"`
	BouquetName          string        `json:"bouquet_name"`
	Stock                float32       `json:"stock"`
	B24BouquetShowActive bool          `json:"b24_bouquet_show_active"`
}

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
func (m *Manager) BouquetSync() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		bouquetID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}
		bouquet, err := m.bouquetRepo.GetByID(bouquetID)
		if err != nil {
			log.Errorf("err update bouquet %v", err)
			m.jsonResponseError(writer, errors.New("err update bouquets"), http.StatusInternalServerError)
			return
		}
		req := &BouquetSync{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, errors.New("err update bouquet"), http.StatusBadRequest)
			return
		}

		// categories, err := m.CategoryList()
		// if err != nil {
		// 	fmt.Println(err)
		// 	return
		// }

		bouquetSync := &model.BouquetSync{
			BouquetID:            bouquetID,
			BitElementID:         req.BitElementID,
			BitCategoryID:        req.BitCategoryID,
			SyncIsActive:         req.SyncIsActive,
			Sort:                 req.Sort,
			BouquetName:          req.BouquetName,
			Stock:                req.Stock,
			B24BouquetShowActive: req.B24BouquetShowActive,
			SearchBouquetName:    nil,
		}

		// check b_element_id is exist in bouquet_sync table
		if req.BitElementID != 0 {
			isUnique, err := m.bouquetSyncRepo.IsBitElementIDUnique(req.BitElementID, bouquetID)
			if err != nil {
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}

			if !isUnique {
				m.jsonResponseError(writer, errors.New("This B24 bouquet is already synced. Please select a different one."), http.StatusBadRequest)
				return
			}
		}

		// add path if bit_element_id param > 0
		if bouquetSync.BitElementID > 0 {
			// if path, found := findPath(categories, int(req.BitCategoryID[0])); found {
			// 	bouquetSync.Path = path
			// 	fmt.Printf("Path for ID %d: /%s\n", int(req.BitCategoryID[0]), path)
			// } else {
			// 	fmt.Printf("ID %d not found\n", int(req.BitCategoryID[0]))
			// }
			if path, found := m.getURL(int(req.BitElementID)); found {
				bouquetSync.Path = path
				fmt.Printf("Path for ID %d: /%s\n", int(req.BitElementID), path)
			} else {
				fmt.Printf("ID %d not found\n", int(req.BitElementID))
			}

			// add search bouquet name
			if searchBouquetName, found := m.getBouquetName(int(req.BitElementID)); found {
				bouquetSync.SearchBouquetName = &searchBouquetName
				fmt.Printf("searchBouquetName %d: /%s\n", int(req.BitElementID), searchBouquetName)
			} else {
				fmt.Printf("ID %d not found\n", int(req.BitElementID))
			}

		}

		if bouquet.BouquetSync == nil {
			// insert data to bouquet_sync table
			if err := m.bouquetSyncRepo.Create(bouquetSync); err != nil {
				log.Errorf("err create boquet sync %v", err)
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}
		} else {
			// update data to bouquet_sync table
			bouquetSync.ID = bouquet.BouquetSync.ID
			if err := m.bouquetSyncRepo.Update(bouquetSync); err != nil {
				log.Errorf("err create boquet sync %v", err)
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}
		}

		// get new bouquet after create
		newBouquet, err := m.bouquetRepo.GetByID(bouquetID)
		if err != nil {
			log.Errorf("err get bouquet %v", err)
			m.jsonResponseError(writer, errors.New("err get bouquets"), http.StatusInternalServerError)
			return
		}

		// create or update data to b24 table if sync_is_active is true
		if bouquetSync.SyncIsActive {
			// check of bit_element_id existing, if existing, create
			if bouquet.BouquetSync == nil {
				// errBouquet := m.createBouquetB24(newBouquet)
				// if errBouquet != nil {
				// 	log.Errorf("err create bouquet to B24 %v", err)
				// 	m.jsonResponseError(writer, errors.New("err create bouquet to B24"), http.StatusInternalServerError)
				// 	return
				// }
				// errBouquet := m.CrmProductAdd(newBouquet)
				// if errBouquet != nil {
				// 	log.Errorf("err create bouquet to B24 %v", err)
				// 	m.jsonResponseError(writer, errBouquet, http.StatusInternalServerError)
				// 	return
				// }
			} else {
				bouquet.UpdatedAt = time.Now()
				errBouquet := m.updateBouquetB24(bouquet, newBouquet)
				if errBouquet != nil {
					log.Errorf("err update bouquet to B24 %v", err)
					m.jsonResponseError(writer, errors.New("err update bouquet to B24"), http.StatusInternalServerError)
					return
				}
				// errBouquet := m.CrmProductUpdate(newBouquet)
				// if errBouquet != nil {
				// 	log.Errorf("err create bouquet to B24 %v", err)
				// 	m.jsonResponseError(writer, errBouquet, http.StatusInternalServerError)
				// 	return
				// }
			}
		}
		// delete b24 bouquet data when old bouquet syncIsActive == true && new bouquet syncIsActive == false
		// if bouquet.BouquetSync != nil && bouquet.BouquetSync.SyncIsActive && !newBouquet.BouquetSync.SyncIsActive {
		// 	errDelete := m.deleteBouquetB24(newBouquet)
		// 	if errDelete != nil {
		// 		log.Errorf("err delete bouquet from B24 %v", errDelete)
		// 		m.jsonResponseError(writer, errors.New("err delete bouquet from B24"), http.StatusInternalServerError)
		// 		return
		// 	}
		// }

		m.jsonResponse(writer, http.StatusOK, newBouquet)
	}
}

func (m *Manager) getURL(targetID int) (string, bool) {
	// Use REST API instead of direct DB
	var productResp map[string]any
	if _, err := m.bitrixCall("catalog.product.get", map[string]any{"id": targetID}, &productResp); err != nil {
		return "", false
	}
	product, ok := productResp["product"].(map[string]any)
	if !ok {
		return "", false
	}

	var beCode string
	if v, ok := product["code"]; ok {
		beCode = toString(v)
	}
	sectionID := 0
	if v, ok := product["iblockSectionId"]; ok {
		sectionID = toInt(v)
	}

	if sectionID == 0 || beCode == "" {
		return "", false
	}

	// fetch section code
	var secResp map[string]any
	if _, err := m.bitrixCall("catalog.section.get", map[string]any{"id": sectionID}, &secResp); err != nil {
		return "", false
	}
	section, ok := secResp["section"].(map[string]any)
	if !ok {
		return "", false
	}
	bsCode := ""
	if v, ok := section["code"]; ok {
		bsCode = toString(v)
	}
	if bsCode == "" {
		return "", false
	}

	return bsCode + "/" + beCode, true
}

func (m *Manager) getBouquetName(ID int) (string, bool) {
	var productResp map[string]any
	if _, err := m.bitrixCall("catalog.product.get", map[string]any{"id": ID}, &productResp); err != nil {
		return "", false
	}
	product, ok := productResp["product"].(map[string]any)
	if !ok {
		return "", false
	}
	name := ""
	if v, ok := product["name"]; ok {
		name = toString(v)
	}
	if name == "" {
		return "", false
	}
	return name, true
}

func (m *Manager) CrmProductAdd(bouquet *model.Bouquet) error {
	// Connect to the Bit24 table
	db, err := m.B24Connect()
	if err != nil {
		return err
	}
	defer db.Close()

	// Add crm.product.add rest api
	urlStr := config.REST_API_BASE_URL + "crm.product.add"
	// Prepare the form data
	formData := url.Values{
		"FIELDS[NAME]":        {bouquet.BouquetSync.BouquetName},
		"FIELDS[CURRENCY_ID]": {"RUB"},
		"FIELDS[PRICE]":       {fmt.Sprintf("%f", bouquet.TotalCost)},
	}
	// Convert form data to URL-encoded string
	formDataStr := formData.Encode()
	reqBody := strings.NewReader(formDataStr)

	// Create a new HTTP request
	req, err := http.NewRequest("POST", urlStr, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Send the HTTP request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	// Handle the HTTP response
	var result map[string]interface{}
	if err := m.handleHttpResponse(resp, &result); err != nil {
		return err
	}

	return nil
}

func (m *Manager) CrmProductUpdate(bouquet *model.Bouquet) error {
	// Connect to the Bit24 table
	db, err := m.B24Connect()
	if err != nil {
		return err
	}
	defer db.Close()

	// Add crm.product.add rest api
	urlStr := config.REST_API_BASE_URL + "crm.product.add"
	// Prepare the form data
	formData := url.Values{
		//"ID":                  {fmt.Sprintf("%d", bouquet.BouquetSync.BitElementID)},
		"FIELDS[NAME]":        {bouquet.BouquetSync.BouquetName},
		"FIELDS[CURRENCY_ID]": {"RUB"},
		"FIELDS[PRICE]":       {fmt.Sprintf("%f", bouquet.TotalCost)},
	}
	// Convert form data to URL-encoded string
	formDataStr := formData.Encode()
	reqBody := strings.NewReader(formDataStr)

	// Create a new HTTP request
	req, err := http.NewRequest("POST", urlStr, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Send the HTTP request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	// Handle the HTTP response
	var result map[string]interface{}
	if err := m.handleHttpResponse(resp, &result); err != nil {
		return err
	}

	return nil
}

func (m *Manager) deleteBouquetB24(newBouquet *model.Bouquet) error {
	return fmt.Errorf("deleteBouquetB24 via direct DB is disabled")
}
func (m *Manager) createBouquetB24(bouquet *model.Bouquet) error {
	return fmt.Errorf("createBouquetB24 via direct DB is disabled; use REST and existing bit_element_id")
}

func (m *Manager) createSearchContent(words []string, searchContentID int64) error {

	// Connect to the Bit24 table
	db, err := m.B24Connect()
	if err != nil {
		return fmt.Errorf("failed to connect to B24 database: %v", err)
	}
	defer db.Close()

	siteIDs := []string{"cb", "nb"}

	// delete existing search_content_id
	deleteQuery := "DELETE FROM b_search_content_title WHERE search_content_id = ? "
	_, err = db.Exec(deleteQuery, searchContentID)
	if err != nil {
		return fmt.Errorf("failed to delete from b_search_content_title: %v", err)
	}

	searchTitleQuery := "INSERT INTO b_search_content_title (search_content_id, site_id, pos, word) VALUES (?, ?, ?, ?)"

	// Iterate over siteIDs
	for _, siteID := range siteIDs {
		// Calculate pos dynamically based on the word
		pos := make([]int, len(words))
		currentPos := 0

		// Prepare the data for insertion
		var dataToInsert [][]interface{}
		for i, w := range words {
			pos[i] = currentPos
			currentPos += len(w) + 1 // Adding 1 for the space between words

			dataToInsert = append(dataToInsert, []interface{}{searchContentID, siteID, pos[i], w})
		}

		for _, w := range words {
			var count int
			err = db.QueryRow("SELECT COUNT(*) FROM b_search_stem WHERE STEM = ?", w).Scan(&count)
			if err != nil {
				return fmt.Errorf("failed to check b_search_stem existence: %v", err)
			}

			if count == 0 {
				searchStemQuery := "INSERT INTO b_search_stem (STEM) VALUES (?)"
				_, err = db.Exec(searchStemQuery, w)
				if err != nil {
					return fmt.Errorf("failed to insert to b_search_stem: %v", err)
				}
			}
		}

		// Insert the data into the table
		for _, data := range dataToInsert {
			_, err := db.Exec(searchTitleQuery, data...)
			if err != nil {
				log.Printf("Error inserting data into b_search_content_title: %v", err)
			}
		}
	}

	return nil
}

func (m *Manager) updateBouquetB24(bouquet, newBouquet *model.Bouquet) error {
	if newBouquet.BouquetSync == nil || newBouquet.BouquetSync.BitElementID == 0 {
		return nil
	}

	var Active string
	if newBouquet.BouquetSync.SyncIsActive {
		Active = "Y"
	} else {
		Active = "N"
	}

	if err := m.backupBitrixProduct(newBouquet.BouquetSync.BitElementID); err != nil {
		return err
	}

	// calculate available quantity by bouquet goods
	minAvailable := -1
	bouquetGoods := newBouquet.BouquetGoods
	if len(bouquetGoods) == 0 {
		items, err := m.bouquetRepo.GetByBouquetID(newBouquet.ID)
		if err == nil {
			bouquetGoods = items
		}
	}
	for _, item := range bouquetGoods {
		if item == nil || item.Good == nil || item.Count <= 0 {
			continue
		}
		name := strings.ToLower(item.Good.Name)
		if strings.Contains(name, "коробк") || strings.Contains(name, "корзин") {
			continue
		}
		available := int(float32(item.Good.Stock) / item.Count)
		if minAvailable == -1 || available < minAvailable {
			minAvailable = available
		}
	}
	if minAvailable < 0 {
		minAvailable = 0
	}

	fields := map[string]any{
		"active":   Active,
		"sort":     newBouquet.BouquetSync.Sort,
		"quantity": minAvailable,
	}
	if minAvailable > 0 {
		fields["available"] = "Y"
	} else {
		fields["available"] = "N"
	}
	if newBouquet.BouquetSync.BouquetName != "" {
		fields["name"] = newBouquet.BouquetSync.BouquetName
	}

	_, err := m.bitrixCall("catalog.product.update", map[string]any{
		"id":     newBouquet.BouquetSync.BitElementID,
		"fields": fields,
	}, nil)
	if err != nil {
		return err
	}
	if err := m.setBitrixPrice(newBouquet.BouquetSync.BitElementID, float64(newBouquet.TotalCost)); err != nil {
		return err
	}

	return nil
}
