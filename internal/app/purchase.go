package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/middleware"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
	"gorm.io/gorm"
)

type PurchaseCreateReq struct {
	PurchaseTypeID int             `json:"purchase_type_id"`
	ClientID       int             `json:"client_id"`
	Revaluation    float32         `json:"revaluation"` // переоценка
	Arrival        float32         `json:"arrival"`     // закупка
	Amount         float32         `json:"amount"`      // приход
	Markup         *float64        `json:"markup"`
	PurchaseGood   []*purchaseGood `json:"goods"`
}

type purchaseGood struct {
	ID       int     `json:"id"`
	NewPrice int     `json:"new_price"`
	NewStock float32 `json:"new_stock"`
}

// PurchaseCreate
// @Tags purchases
// @Description purchase create
// @Param message body PurchaseCreateReq true "Create purchase"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.Purchase
// @Router /purchases [post]
// @Security     ApiKeyAuth
//
//nolint:funlen,gocyclo
func (m *Manager) PurchaseCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()

		req := &PurchaseCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("err create purchase"), http.StatusInternalServerError)
			return
		}

		currentUserLogin := request.Context().Value(middleware.UserLoginKeyCtx)

		user, err := m.userRepo.GetByLogin(fmt.Sprintf("%s", currentUserLogin))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error user not found"), http.StatusNotFound)
				return
			}
			log.Errorf("err %v", err)
			m.jsonResponseError(writer, errors.New("error get user"), http.StatusInternalServerError)
			return
		}

		client, err := m.clientRepo.GetByID(req.ClientID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error client not found"), http.StatusNotFound)
				return
			}
			log.Errorf("err %v", err)
			m.jsonResponseError(writer, errors.New("error get client"), http.StatusInternalServerError)
			return
		}

		if validationErr := validatePurchaseCreateRequest(req); validationErr != nil {
			m.jsonResponseError(writer, validationErr, http.StatusInternalServerError)
			return
		}

		goodIDs := make([]int, 0)
		for _, v := range req.PurchaseGood {
			goodIDs = append(goodIDs, v.ID)
		}

		goods, err := m.goodRepo.GetByIDs(goodIDs)
		if err != nil {
			log.Errorf("err %v", err)
			m.jsonResponseError(writer, errors.New("error get goods"), http.StatusInternalServerError)
			return
		}

		oldGoods, err := m.goodRepo.GetByIDs(goodIDs)
		if err != nil {
			log.Errorf("err %v", err)
			m.jsonResponseError(writer, errors.New("error get goods"), http.StatusInternalServerError)
			return
		}
		revaluation := float32(0)
		purchaseGoodModels := make([]*model.PurchaseGood, 0)
		updGoods := make([]*model.Good, 0)
		for _, p := range req.PurchaseGood {
			var good *model.Good
			for _, g := range goods {
				if g.ID == p.ID {
					good = g
					break
				}
			}
			if good == nil {
				continue
			}

			if good.Price != p.NewPrice || p.NewStock != 0 {
				purchaseGoodModels = append(purchaseGoodModels, &model.PurchaseGood{
					OldPrice: good.Price,
					NewPrice: p.NewPrice,
					OldStock: good.Stock,
					NewStock: good.Stock + p.NewStock,
					GoodID:   good.ID,
				})

				if p.NewStock != 0 {
					good.Stock += p.NewStock
				}

				if good.Price != p.NewPrice {
					good.Price = p.NewPrice
				}

				revaluation += float32(p.NewPrice)*good.Stock - float32(good.Price)*good.Stock
				updGoods = append(updGoods, good)
			}
		}

		opType := req.PurchaseTypeID
		purchaseModel := &model.Purchase{
			PurchaseTypeID: opType,
			ClientID:       client.ID,
			UserID:         user.ID,
			IsDeleted:      false,
			Amount:         req.Amount,
			Markup:         req.Markup,
			PurchaseGoods:  purchaseGoodModels,
			CreatedAt:      time.Now(),
		}

		if opType == 1 { //coming
			purchaseModel.Arrival = req.Arrival
		}

		if opType == 2 { //revaluation
			// purchaseModel.Revaluation = revaluation
			purchaseModel.Revaluation = req.Amount
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		// add transactions
		for _, g := range updGoods {
			// oldGood, err := m.goodRepo.GetByID(g.ID)
			// if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			// 	m.jsonResponseError(writer, errors.New("error get good"), http.StatusInternalServerError)
			// 	return
			// }
			var oldGood *model.Good
			for _, definedGood := range oldGoods {
				if definedGood.ID == g.ID {
					oldGood = definedGood
					break
				}
			}

			if errUpdate := m.goodRepo.Update(g); errUpdate != nil {
				m.jsonResponseError(writer, errUpdate, http.StatusInternalServerError)
				return
			}

			// add goods history
			err = m.goodsHistory(oldGood, g, currentUser.ID)
			if err != nil {
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
		}
		_, err = tx.PurchaseRepo.Create(purchaseModel)
		if err != nil {
			log.Errorf("err create purchase %v", err)
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		response := map[string]interface{}{
			"goods":    oldGoods,
			"updGoods": updGoods,
		}

		m.jsonResponse(writer, http.StatusCreated, response)
	}
}

func (m *Manager) PurchaseSyncCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		req := &struct {
			Goods    []*model.Good `json:"goods"`
			UpdGoods []*model.Good `json:"updGoods"`
		}{}

		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("err create purchase"), http.StatusInternalServerError)
			return
		}
		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}
		for _, g := range req.UpdGoods {
			// Find the corresponding good in the goods array
			var oldGood *model.Good
			for _, definedGood := range req.Goods {
				if definedGood.ID == g.ID {
					oldGood = definedGood
					break
				}
			}

			if oldGood == nil {
				m.jsonResponseError(writer, fmt.Errorf("good with ID %d not found", g.ID), http.StatusBadRequest)
				return
			}

			// Check if user is admin or manager (groupID 1 or 14)
			if currentUser.GroupID == 1 || currentUser.GroupID == 14 {
				m.b24SyncGoods(oldGood, g, currentUser)
			}
		}
		m.jsonResponse(writer, http.StatusCreated, "success")
	}
}

func validatePurchaseCreateRequest(req *PurchaseCreateReq) error {
	return validation.ValidateStruct(req,
		// validation.Field(&req.PurchaseTypeID, validation.Required, validation.In(
		// // string(model.ComingOpType),
		// // string(model.RevaluationOpType),
		// // string(model.InventoryOpType),
		// // string(model.DefectOpType),
		// )),
		validation.Field(&req.PurchaseGood, validation.Required, validation.Length(1, 0)),
	)
}
func (m *Manager) b24SyncGoods(oldGood *model.Good, newGood *model.Good, currentUser *model.User) {
	// get bit client id from setting model
	setting, err := m.settingRemoteRepo.GetByID(1)
	if err != nil {
		log.Errorf("failed to retrieve setting %v", err)
		return
	}

	BitClientID := setting.ClientID

	//get bouquets_id by BitClientID
	bouquetIDs, err := m.bouquetRepo.GetBouquetIDByClientID(BitClientID)
	if err != nil {
		fmt.Printf("Error retrieving bouquet IDs: %v\n", err)
		return
	}

	if len(bouquetIDs) > 0 {

		// get goods id and change price, update original price
		bouquetGoods, err := m.bouquetRepo.GetByGoodsAndBouquetID(oldGood.ID, bouquetIDs)
		if err != nil {
			log.Errorf("failed to retrieve bouquet goods %v", err)
			return
		}

		if oldGood.Price != newGood.Price || oldGood.Stock != newGood.Stock {

			// Update total cost and client ID by bouquet ID
			for _, bouquetGood := range bouquetGoods {
				// get bouquet data by id
				bouquet, err := m.bouquetRepo.GetByID(bouquetGood.BouquetID)
				if err != nil {
					log.Errorf("failed to get bouquet %v", err)
					return
				}
				if bouquet.BouquetSync == nil || !bouquet.BouquetSync.SyncIsActive || bouquet.BouquetSync.BitElementID == 0 {
					continue
				}
				// // test
				// if bouquetGood.BouquetID == 66263 {
				// 	println(1)
				// }
				// calc total cost
				sumSale := bouquet.SumSale // discount price
				deliveryCost := bouquet.DeliveryCost
				sumDecorAdditional := bouquet.SumDecorAdditional
				decorPercent := bouquet.DecorPercent

				bouquetGoodItems, err := m.bouquetRepo.GetByBouquetID(bouquet.ID)
				if err != nil {
					log.Errorf("failed to retrieve bouquet goods %v", err)
					return
				}

				goodsPrice := 0
				for _, item := range bouquetGoodItems {
					goodsPrice += int(float32(item.Good.Price) * item.Count)
				}
				// goodsPrice := int(float32(newGood.Price) * bouquetGood.Count)
				decorCost := math.Ceil(float64(goodsPrice) * (float64(decorPercent) / 100.0))
				totalCost := goodsPrice + int(decorCost) + deliveryCost + sumDecorAdditional - sumSale

				// update total_cost and client_id of bouquet by id
				err = m.bouquetRepo.UpdateBouquet(bouquetGood.BouquetID, totalCost, int(decorCost))
				if err != nil {
					log.Errorf("failed to update bouquet %v", err)
					return
				}

				newBouquet, err := m.bouquetRepo.GetByID(bouquetGood.BouquetID)
				if err != nil {
					log.Errorf("failed to get bouquet data %v", err)
					return
				}
				bouquet.UpdatedAt = time.Now()

				// update bouquet to bit24
				if bouquet.BouquetSync != nil && setting.GoodsSyncActive {
					if bouquet.BouquetSync.SyncIsActive && bouquet.BouquetSync.B24BouquetShowActive && bouquet.ClientID == BitClientID {
						errBouquet := m.updateBouquetB24(bouquet, newBouquet)
						if errBouquet != nil {
							log.Errorf("err update bouquet to B24 %v", err)
							return
						}
					}
				}

				// create bouquet history
				err = m.bouquetsHistory(bouquet, newBouquet, currentUser.ID)
				if err != nil {
					log.Errorf("err create bouquet history %v", err)
				}

			}
		}
	}

	err = m.goodsHistory(oldGood, newGood, currentUser.ID)
	if err != nil {
		log.Errorf("err create goods history %v", err)
	}

	if newGood.SyncIsActive && setting.GoodsSyncActive {
		if newGood.BitElementID != 0 {
			// update good to b_ibock_element table
			errGoods := m.updateElementB24(newGood, oldGood)
			if errGoods != nil {
				// log.Errorf("err create order to B24 %v", errCreateOrder)
				log.Errorf("err update goods to B24 %v", err)
				return
			}
		} else {
			// create goods to b_iblock_element table
			// errGoods := m.createElementB24(newGood)
			// if errGoods != nil {
			// 	// log.Errorf("err create order to B24 %v", errCreateOrder)
			// 	log.Errorf("err create goods to B24 %v", err)
			// 	return
			// }
		}
	}

}

type PurchaseListResponse struct {
	Purchases []*purchaseSimple `json:"purchases"`
}

type purchaseSimple struct {
	ID             int             `json:"id"`
	PurchaseTypeID int             `json:"purchase_type_id"`
	Revaluation    float32         `json:"revaluation"` // переоценка
	Arrival        float32         `json:"arrival"`     // закупка
	Amount         float32         `json:"amount"`      // приход
	UserName       string          `json:"user_name"`
	CompanyName    string          `json:"company_name"`
	Markup         *float64        `json:"markup"`
	PurchaseGoods  []*purchaseGood `json:"purchase_goods"`
	CreatedAt      time.Time       `json:"created_at"`
}

// PurchaseList
// @Tags purchases
// @Description purchase list
// @Param operation_type path string false "operation type allows: coming,revaluation,inventory,defect"
// @Param start_date path string false "date format: 2006-01-02"
// @Param end_date path string false "date format: 2006-01-02"
// @Param page path int true "page number"
// @Param page_limit path int true "page items limit"
// @Produce  json
// @Success 200 {object} PurchaseListResponse
// @Router /purchases [get]
// @Security     ApiKeyAuth
func (m *Manager) PurchaseList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		page, _ := strconv.Atoi(request.URL.Query().Get("page"))
		pageLimit, _ := strconv.Atoi(request.URL.Query().Get("page_limit"))
		// PurchaseTypeID, _ := strconv.Atoi(request.URL.Query().Get("purchase_type_id"))
		PurchaseTypeID, _ := strconv.Atoi(request.URL.Query().Get("purchase_type_id"))
		GoodID, _ := strconv.Atoi(request.URL.Query().Get("good_id"))

		filter := &repository.PurchaseListFilter{
			Limit:          50,
			Page:           1,
			PurchaseTypeID: PurchaseTypeID,
			GoodID:         GoodID,
			StartDate:      time.Time{},
			EndDate:        time.Time{},
		}
		if page > 1 {
			filter.Page = page
		}

		if pageLimit >= 1 {
			filter.Limit = pageLimit
		}

		if PurchaseTypeID != 0 {
			filter.PurchaseTypeID = PurchaseTypeID
		}

		if GoodID != 0 {
			filter.GoodID = GoodID
		}

		startDate, err := time.Parse(layoutISO, request.URL.Query().Get("start_date"))
		if err == nil {
			filter.StartDate = startDate
		}

		endDate, err := time.Parse(layoutISO, request.URL.Query().Get("end_date"))
		if err == nil {
			filter.EndDate = endDate
		}

		var orderBy []repository.OrderByCriteria
		orderByJSON := request.URL.Query().Get("order_by")

		if orderByJSON != "" {
			// Parse the JSON object
			var orderByMap map[string]string
			if err := json.Unmarshal([]byte(orderByJSON), &orderByMap); err != nil {
				log.Errorf("error parsing order_by JSON: %v", err)
				m.jsonResponseError(writer, errors.New("error parsing order_by JSON"), http.StatusBadRequest)
				return
			}

			// Convert the map to OrderByCriteria
			for field, orderType := range orderByMap {
				orderBy = append(orderBy, repository.OrderByCriteria{Field: field, Type: orderType})
			}
		}

		purchases, err := m.purchaseRepo.List(filter, orderBy)
		if err != nil {
			log.Errorf("err get list purchases %v", err)
			m.jsonResponseError(writer, errors.New("err get list purchases "), http.StatusInternalServerError)
			return
		}

		// resp := make([]*purchaseSimple, 0, len(purchases))
		// for _, p := range purchases {
		// 	purchase := &purchaseSimple{
		// 		ID:             p.ID,
		// 		PurchaseTypeID: p.PurchaseTypeID,
		// 		Revaluation:    p.Revaluation,
		// 		Arrival:        p.Arrival,
		// 		Amount:         p.Amount,
		// 		Markup:         p.Markup,
		// 		PurchaseGoods:  []*p.purchaseGood,
		// 		CreatedAt:      p.CreatedAt,
		// 	}
		// 	if p.User != nil {
		// 		purchase.UserName = p.User.Name
		// 	}
		// 	if p.Client != nil {
		// 		purchase.CompanyName = p.Client.Name
		// 	}
		// 	resp = append(resp, purchase)
		// }
		m.jsonResponse(writer, http.StatusOK, purchases)
		// m.jsonResponse(writer, http.StatusOK, &PurchaseListResponse{Purchases: resp})
	}
}

type PurchaseGetResponse struct {
	ID             int                   `json:"id"`
	PurchaseTypeID int                   `json:"purchase_type_id"`
	Revaluation    float32               `json:"revaluation"` // переоценка
	Arrival        float32               `json:"arrival"`     // закупка
	Amount         float32               `json:"amount"`      // приход
	Markup         *float64              `json:"markup"`      // приход
	PurchaseGoods  []*purchaseGoodSimple `json:"purchase_goods"`
}

type purchaseGoodSimple struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	NewPrice int     `json:"new_price"`
	OldPrice int     `json:"old_price"`
	NewStock float32 `json:"new_stock"`
	OldStock float32 `json:"old_stock"`
}

// PurchaseGet
// @Tags purchases
// @Description purchase get
// @Param id path string id "id for purchase"
// @Produce  json
// @Success 200 {object} PurchaseGetResponse
// @Router /purchases/{id} [get]
// @Security     ApiKeyAuth
func (m *Manager) PurchaseGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		id, _ := strconv.Atoi(params.ByName("id"))
		purchase, err := m.purchaseRepo.GetByID(id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
				return
			}
			log.Errorf("err get purchase %v", err)
			m.jsonResponseError(writer, errors.New("err get purchase "), http.StatusInternalServerError)
			return
		}

		purchaseResponse := &PurchaseGetResponse{
			ID:             purchase.ID,
			PurchaseTypeID: purchase.PurchaseTypeID,
			Revaluation:    purchase.Revaluation,
			Arrival:        purchase.Arrival,
			Amount:         purchase.Amount,
			Markup:         purchase.Markup,
		}

		purchaseGoods := make([]*purchaseGoodSimple, 0, len(purchase.PurchaseGoods))
		for _, p := range purchase.PurchaseGoods {
			good := &purchaseGoodSimple{
				ID:       p.ID,
				NewPrice: p.NewPrice,
				OldPrice: p.OldPrice,
				NewStock: p.NewStock,
				OldStock: p.OldStock,
			}
			if p.Good != nil {
				good.Name = p.Good.Name
				if (good.Name == "") && (p.Good.BitElementID != 0) {
					good.Name, err = m.B24GetNameByID(p.Good.BitElementID)
					if err != nil {
						log.Errorf("err getting name for bit_element_id %d: %v", p.Good.BitElementID, err)
					}
				}
			}

			purchaseGoods = append(purchaseGoods, good)
		}
		purchaseResponse.PurchaseGoods = purchaseGoods

		m.jsonResponse(writer, http.StatusOK, purchaseResponse)
	}
}

func (m *Manager) PurchaseType() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		purchaseType, err := m.purchaseRepo.PurcahseTypeList()
		if err != nil {
			log.Errorf("err get purchase type list %v", err)
			m.jsonResponseError(writer, errors.New("err get purchase type list"), http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, purchaseType)
	}
}
