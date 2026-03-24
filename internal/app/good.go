package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/lib/pq"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
	"gorm.io/gorm"
)

type GoodCreateReq struct {
	Name              string        `json:"name"`
	Price             int           `json:"price"`
	SortIndex         int           `json:"sort_index"`
	Stock             float32       `json:"stock"`
	Color             string        `json:"color"`
	BitCategoryID     pq.Int64Array `json:"bit_category_id"`
	SyncIsActive      bool          `json:"sync_is_active"`
	B24GoodShowActive bool          `json:"b24_good_show_active"`
	BitElementID      int           `json:"bit_element_id"`
	StoreActive       bool          `json:"store_active"`
	StoreID           int           `json:"store_id"`
}

// GoodCreate
// @Tags goods
// @Description good create
// @Param message body GoodCreateReq true "Create good req"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.Good
// @Router /goods [post]
// @Security     ApiKeyAuth
func (m *Manager) GoodCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()

		goodCreateReq := &GoodCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(goodCreateReq); err != nil {
			m.jsonResponseError(writer, errors.New("err create good"), http.StatusInternalServerError)
			return
		}

		good, err := tx.GoodRepo.Create(&model.Good{
			Name:              goodCreateReq.Name,
			IsDeleted:         false,
			Price:             goodCreateReq.Price,
			SortIndex:         goodCreateReq.SortIndex,
			Stock:             goodCreateReq.Stock,
			Color:             goodCreateReq.Color,
			BitElementID:      goodCreateReq.BitElementID,
			BitCategoryID:     pq.Int64Array(goodCreateReq.BitCategoryID),
			B24GoodShowActive: goodCreateReq.B24GoodShowActive,
			SyncIsActive:      goodCreateReq.SyncIsActive,
			StoreID:           goodCreateReq.StoreID,
			StoreActive:       goodCreateReq.StoreActive,
		})

		if err != nil {
			log.Error(err)
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		setting, _ := m.settingRemoteRepo.GetByID(1)
		if err != nil {
			log.Error(err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if goodCreateReq.SyncIsActive && setting.GoodsSyncActive {
			if goodCreateReq.BitElementID != 0 {

				// update good to b_ibock_element table
				errGoods := m.updateElementB24(good, good)
				if errGoods != nil {
					log.Errorf("err update goods to B24 %v", err)
					m.jsonResponseError(writer, errors.New("err update goods to B24"), http.StatusInternalServerError)
					return
				}
			} else {
				// create goods to b_iblock_element table
				errGoods := m.createElementB24(good)
				if errGoods != nil {
					log.Errorf("err create goods to B24 %v", err)
					m.jsonResponseError(writer, errors.New("err create goods to B24"), http.StatusInternalServerError)
					return
				}
			}
		}

		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, good)
	}
}

// GoodList
// @Tags goods
// @Description goods list
// @Produce  json
// @Success 200 {object} []model.Good
// @Router /goods [get]
// @Security     ApiKeyAuth
func (m *Manager) GoodList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		page, _ := strconv.Atoi(request.URL.Query().Get("page"))
		pageLimit, _ := strconv.Atoi(request.URL.Query().Get("page_limit"))
		storeID, _ := strconv.Atoi(request.URL.Query().Get("store_id"))

		filter := &repository.GoodListFilter{
			Limit: 25,
			Page:  1,
		}

		if page > 1 {
			filter.Page = page
		}
		if pageLimit >= 1 {
			filter.Limit = pageLimit
		}
		if storeID > 0 {
			filter.StoreID = storeID
		}
		if request.URL.Query().Get("name") != "" {
			filter.Name = request.URL.Query().Get("name")
		}

		goods, err := m.goodRepo.List(filter)
		if err != nil {
			log.Errorf("err get list %v", err)
			m.jsonResponseError(writer, errors.New("err get list goods"), http.StatusInternalServerError)
			return
		}

		// Check and update the Name field if it is null
		for _, good := range goods {
			if good.Name == "" && good.BitElementID != 0 {
				name, err := m.B24GetNameByID(good.BitElementID)
				if err != nil {
					log.Errorf("err getting name for bit_element_id %d: %v", good.BitElementID, err)
				}
				good.Name = name
			}
		}

		m.jsonResponse(writer, http.StatusOK, goods)
	}
}

// GoodGet
// @Tags goods
// @Description goods get
// @Param id path int true "id"
// @Produce  json
// @Success 200 {object} model.Good
// @Router /goods/{id} [get]
// @Security     ApiKeyAuth
func (m *Manager) GoodGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		goodID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		good, err := m.goodRepo.GetByID(goodID)
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("error get good"), http.StatusInternalServerError)
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}

		if good.Name == "" && good.BitElementID != 0 && good.SyncIsActive {
			name, err := m.B24GetNameByID(good.BitElementID)
			if err != nil {
				log.Errorf("err getting name for bit_element_id %d: %v", good.BitElementID, err)
			}
			good.Name = name
		}

		m.jsonResponse(writer, http.StatusOK, good)
	}
}

type GoodUpdateReq struct {
	Name              *string        `json:"name"`
	Price             *int           `json:"price"`
	SortIndex         *int           `json:"sort_index"`
	Stock             *float32       `json:"stock"`
	Color             *string        `json:"color"`
	BitCategoryID     *pq.Int64Array `json:"bit_category_id"`
	SyncIsActive      *bool          `json:"sync_is_active"`
	B24GoodShowActive *bool          `json:"b24_good_show_active"`
	BitElementID      *int           `json:"bit_element_id"`
	IsDeleted         *bool          `json:"is_deleted"`
	StoreActive       *bool          `json:"store_active"`
	StoreID           *int           `json:"store_id"`
}

// GoodUpdate
// @Tags goods
// @Description good update
// @Param message body GoodUpdateReq true "Update good req"
// @Param id path int true "id"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.Good
// @Router /goods/{id} [post]
// @Security     ApiKeyAuth
func (m *Manager) GoodUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()

		goodID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		goodUpdateReq := &GoodUpdateReq{}
		if errDecode := json.NewDecoder(request.Body).Decode(goodUpdateReq); errDecode != nil {
			m.jsonResponseError(writer, errors.New("err update good"), http.StatusInternalServerError)
			return
		}

		good, err := tx.GoodRepo.GetByID(goodID)
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			_ = tx.Rollback()
			m.jsonResponseError(writer, errors.New("error get good"), http.StatusInternalServerError)
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = tx.Rollback()
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}

		// oldGood, err := tx.GoodRepo.GetByID(goodID)
		// if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		// 	_ = tx.Rollback()
		// 	m.jsonResponseError(writer, err, http.StatusInternalServerError)
		// 	return
		// }
		m.fillUpdateGoodRequest(good, goodUpdateReq)

		if err := tx.GoodRepo.Update(good); err != nil {
			log.Errorf("err update good %v", err)
			_ = tx.Rollback()
			m.jsonResponseError(writer, errors.New("error update good"), http.StatusInternalServerError)
			return
		}
		// change bouquet goods
		// currentUser, errGetUser := m.currentUser(request)
		// if errGetUser != nil {
		// 	log.Error(errGetUser)
		// 	m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
		// 	return
		// }

		// sync goods
		// if currentUser.GroupID == 1 || currentUser.GroupID == 14 { //user is admin or manager
		// 	if oldGood.B24GoodShowActive && oldGood.SyncIsActive {
		// 		m.b24SyncGoods(oldGood, good, currentUser)
		// 	}
		// }

		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, good)
	}
}

func (m *Manager) GoodSortUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()

		goodID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		goodUpdateReq := &GoodUpdateReq{}
		if errDecode := json.NewDecoder(request.Body).Decode(goodUpdateReq); errDecode != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		good, err := m.goodRepo.GetByID(goodID)
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		// oldGood, err := m.goodRepo.GetByID(goodID)
		// if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		// 	m.jsonResponseError(writer, errors.New("error get good"), http.StatusInternalServerError)
		// 	return
		// }
		m.fillUpdateGoodRequest(good, goodUpdateReq)

		if err := tx.GoodRepo.Update(good); err != nil {
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		// change bouquet goods
		// currentUser, errGetUser := m.currentUser(request)
		// if errGetUser != nil {
		// 	log.Error(errGetUser)
		// 	m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
		// 	return
		// }
		//m.b24SyncGoods(oldGood, good, currentUser)
		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, good)
	}
}

func (m *Manager) fillUpdateGoodRequest(good *model.Good, req *GoodUpdateReq) {
	if req.Name != nil {
		good.Name = *req.Name
	}

	if req.Color != nil {
		good.Color = *req.Color
	}

	if req.Stock != nil {
		good.Stock = *req.Stock
	}

	if req.Price != nil {
		good.Price = *req.Price
	}

	if req.SortIndex != nil {
		good.SortIndex = *req.SortIndex
	}

	if req.BitElementID != nil {
		good.BitElementID = *req.BitElementID
	}

	if req.BitCategoryID != nil {
		good.BitCategoryID = pq.Int64Array(*req.BitCategoryID)
	}

	if req.SyncIsActive != nil {
		good.SyncIsActive = *req.SyncIsActive
	}

	if req.B24GoodShowActive != nil {
		good.B24GoodShowActive = *req.B24GoodShowActive
	}

	if req.IsDeleted != nil {
		good.IsDeleted = *req.IsDeleted
	}

	if req.StoreActive != nil {
		good.StoreActive = *req.StoreActive
	}

	if req.StoreID != nil {
		good.StoreID = *req.StoreID
	}
}

func (m *Manager) B24GetNameByID(BitElementID int) (string, error) {
	if BitElementID == 0 {
		return "", nil
	}
	var resp map[string]any
	if _, err := m.bitrixCall("catalog.product.get", map[string]any{"id": BitElementID}, &resp); err != nil {
		return "", err
	}
	product, ok := resp["product"].(map[string]any)
	if !ok {
		return "", fmt.Errorf("bitrix: product not found")
	}
	name := ""
	if v, ok := product["name"]; ok {
		name = toString(v)
	}
	return name, nil
}

func (m *Manager) createElementB24(good *model.Good) error {
	return fmt.Errorf("createElementB24 via direct DB is disabled; set bit_element_id and update via REST")
}

func (m *Manager) updateElementB24(good, oldGood *model.Good) error {
	if good.BitElementID == 0 {
		return nil
	}

	var Active string
	if good.SyncIsActive {
		Active = "Y"
	} else {
		Active = "N"
	}
	if good.IsDeleted {
		Active = "N"
	}

	if err := m.backupBitrixProduct(good.BitElementID); err != nil {
		return err
	}

	fields := map[string]any{
		"active":   Active,
		"sort":     good.SortIndex,
		"quantity": good.Stock,
	}
	if good.Stock > 0 {
		fields["available"] = "Y"
	} else {
		fields["available"] = "N"
	}
	if good.Name != "" {
		fields["name"] = good.Name
	}

	_, err := m.bitrixCall("catalog.product.update", map[string]any{
		"id":     good.BitElementID,
		"fields": fields,
	}, nil)
	if err != nil {
		return err
	}
	if err := m.setBitrixPrice(good.BitElementID, float64(good.Price)); err != nil {
		return err
	}

	return nil
}

func (m *Manager) goodsHistory(oldGoods *model.Good, newGoods *model.Good, updatedID int) error {
	changeHistory := model.ChangeHistory{
		ChangeContents: "",
		BizID:          newGoods.ID,
		Type:           "goods",
		UpdatedBy:      updatedID,
		UpdatedAt:      time.Now(),
	}

	if oldGoods.Name != newGoods.Name {
		changeHistory.ChangeContents += fmt.Sprintf("Name (%v to %v), ", oldGoods.Name, newGoods.Name)
	}

	if oldGoods.Price != newGoods.Price {
		changeHistory.ChangeContents += fmt.Sprintf("Price (%v to %v), ", oldGoods.Price, newGoods.Price)
	}

	if oldGoods.SortIndex != newGoods.SortIndex {
		changeHistory.ChangeContents += fmt.Sprintf("Sort Index (%v to %v), ", oldGoods.SortIndex, newGoods.SortIndex)
	}

	if oldGoods.Stock != newGoods.Stock {
		changeHistory.ChangeContents += fmt.Sprintf("Stock (%v to %v), ", oldGoods.Stock, newGoods.Stock)
	}

	if oldGoods.IsDeleted != newGoods.IsDeleted {
		changeHistory.ChangeContents += fmt.Sprintf("Is_Deleted (%v to %v), ", oldGoods.IsDeleted, newGoods.IsDeleted)
	}

	if oldGoods.Color != newGoods.Color {
		changeHistory.ChangeContents += fmt.Sprintf("Color (%v to %v), ", oldGoods.Color, newGoods.Color)
	}

	if oldGoods.BitElementID != newGoods.BitElementID {
		changeHistory.ChangeContents += fmt.Sprintf("BitElementID (%v to %v), ", oldGoods.BitElementID, newGoods.BitElementID)
	}

	// if len(oldGoods.BitCategoryID) != len(newGoods.BitCategoryID) {
	// 	changeHistory.ChangeContents += fmt.Sprintf("Name (%v to %v), ", oldGoods.BitCategoryID, newGoods.BitCategoryID)
	// }

	if oldGoods.SyncIsActive != newGoods.SyncIsActive {
		changeHistory.ChangeContents += fmt.Sprintf("SyncIsActive (%v to %v), ", oldGoods.SyncIsActive, newGoods.SyncIsActive)
	}

	if oldGoods.B24GoodShowActive != newGoods.B24GoodShowActive {
		changeHistory.ChangeContents += fmt.Sprintf("b24 good show active (%v to %v), ", oldGoods.B24GoodShowActive, newGoods.B24GoodShowActive)
	}

	if changeHistory.ChangeContents != "" {
		err := m.historyRepo.CreateChangeHistory(&changeHistory)
		if err != nil {
			return err // Return the error
		}
	}

	return nil
}

//MARKER
