package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
	"gorm.io/gorm"
)

type UpdateOrderStatusReq struct {
	OrderID         int           `json:"order_id"`
	OrderStatusID   int           `json:"order_status_id"`
	DeliveryComment string        `json:"delivery_comment"`
	CourierID       int           `json:"courier_id"`
	OrderGoods      []*OrderGoods `json:"order_goods"`
}

type MultiUpdateOrderStatusReq struct {
	OrderIDs      []int `json:"order_ids"`
	OrderStatusID int   `json:"order_status_id"`
	CourierID     int   `json:"courier_id"`
}

type UpdateOrderCommentReq struct {
	OrderID int    `json:"order_id"`
	Comment string `json:"comment"`
}

type OrderCountRes struct {
	OrderCount int `json:"order_count"`
}

type OrderByCriteria struct {
	Field string `json:"field"`
	Type  string `json:"type"`
}

// OrderList
// @Tags orders
// @Description order list
// @Produce  json
// @Param page path int true "page number"
// @Param page_limit path int true "page items limit"
// @Param order_status path string false "filter by order status: completed,additionalOrder,delivered,deliveredForDelivery,canceled,ended"
// @Param client_id path string false "client id"
// @Param user_id path string false "user_id"
// @Param user_id path string false "user id who create order"
// @Param times_of_day path string false "morning,noon,evening"
// @Param start_date path string false "start date format: 2006-01-02"
// @Param end_date path string false "end date format: 2006-01-02"
// @Success 200 {object} []adapter.Order
// @Router /orders [get]
// @Security     ApiKeyAuth
func (m *Manager) OrderList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		page, _ := strconv.Atoi(request.URL.Query().Get("page"))
		pageLimit, _ := strconv.Atoi(request.URL.Query().Get("page_limit"))
		clientID, _ := strconv.Atoi(request.URL.Query().Get("client_id"))
		userID, _ := strconv.Atoi(request.URL.Query().Get("user_id"))
		searchOrderID, _ := strconv.Atoi(request.URL.Query().Get("search_order_id"))
		orderID, _ := strconv.Atoi(request.URL.Query().Get("order_id"))
		orderStatusID, _ := strconv.Atoi(request.URL.Query().Get("order_status_id"))
		deliveryTypeID, _ := strconv.Atoi(request.URL.Query().Get("delivery_type_id"))
		CourierID, _ := strconv.Atoi(request.URL.Query().Get("courier_id")) // push again
		StoreID, _ := strconv.Atoi(request.URL.Query().Get("store_id"))
		orderStatusIDsStr := request.URL.Query().Get("order_status_ids")
		orderIDsStr := request.URL.Query().Get("order_ids")

		filter := &repository.OrderListFilter{
			Page:  1,
			Limit: 50,
		}
		if page > 1 {
			filter.Page = page
		}
		if pageLimit >= 1 {
			filter.Limit = pageLimit
		}
		if clientID > 0 {
			filter.ClientID = clientID
		}
		if userID > 0 {
			filter.UserID = userID
		}
		if orderStatusID > 0 {
			filter.OrderStatusID = orderStatusID
		}
		if request.URL.Query().Get("times_of_day") != "" {
			filter.TimesOfDayType = model.TimesOfDayType(request.URL.Query().Get("times_of_day"))
		}
		if deliveryTypeID > 0 {
			filter.DelveryTypeID = deliveryTypeID
		}
		if StoreID > 0 {
			filter.StoreID = StoreID
		}
		if CourierID > 0 {
			filter.CourierID = CourierID
		}
		if orderID > 0 {
			filter.OrderID = orderID
		}
		if searchOrderID > 0 {
			filter.SearchOrderID = searchOrderID
		}

		if orderStatusIDsStr != "" {
			orderStatusIDsStrArr := strings.Split(orderStatusIDsStr, ",")
			orderStatusIDs := make([]int, len(orderStatusIDsStrArr))

			for i, idStr := range orderStatusIDsStrArr {
				id, err := strconv.Atoi(idStr)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusBadRequest)
					return
				}
				orderStatusIDs[i] = id
			}

			filter.OrderStatusIDs = orderStatusIDs
		}

		if orderIDsStr != "" {
			orderIDsStrArr := strings.Split(orderIDsStr, ",")
			orderIDs := make([]int, len(orderIDsStrArr))

			for i, idStr := range orderIDsStrArr {
				id, err := strconv.Atoi(idStr)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusBadRequest)
					return
				}
				orderIDs[i] = id
			}

			filter.OrderIDs = orderIDs
		}

		var startDate time.Time
		startDate, _ = time.Parse(layoutISO, request.URL.Query().Get("start_date"))
		if !startDate.IsZero() {
			filter.StartDate = startDate
		}

		var endDate time.Time
		endDate, _ = time.Parse(layoutISO, request.URL.Query().Get("end_date"))
		if !endDate.IsZero() {
			filter.EndDate = endDate
		}

		var orderBy []repository.OrderByCriteria
		orderByJSON := request.URL.Query().Get("order_by")

		if orderByJSON != "" {
			// Parse the JSON object sorry are you there?y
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

		orders, err := m.orderRepo.List(filter, orderBy)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		// append ordergoods to bouquets
		// for _, order := range orders {
		// 	for _, good := range order.OrderGoods {
		// 		var name string
		// 		var source string

		// 		if good.GoodID != nil && good.Good != nil {
		// 			name = good.Good.Name
		// 			source = "goods"
		// 		} else if good.SyncedBouquet != nil {
		// 			name = *good.SyncedBouquet.SearchBouquetName
		// 			source = "bouquet_sync"
		// 		} else {
		// 			name = "Неизвестный товар"
		// 			source = "bouquet"
		// 		}

		// 		bouquetLike := model.OrderBouquet{
		// 			ID:      good.ID, // or generate negative ID to avoid conflict
		// 			Name:    name,
		// 			Count:   good.Count,
		// 			Place:   good.Place,
		// 			OrderID: good.OrderID,
		// 			Done:    good.Done,
		// 			Source:  &source, // optional: add this field to Bouquet struct if needed
		// 		}

		// 		order.Bouquets = append(order.Bouquets, &bouquetLike)
		// 	}
		// }

		m.jsonResponse(writer, http.StatusOK, orders)
	}
}

func (m *Manager) OrderCount() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		clientID, _ := strconv.Atoi(request.URL.Query().Get("client_id"))
		userID, _ := strconv.Atoi(request.URL.Query().Get("user_id"))
		orderStatusID, _ := strconv.Atoi(request.URL.Query().Get("order_status_id"))
		deliveryTypeID, _ := strconv.Atoi(request.URL.Query().Get("delivery_type_id"))

		filter := &repository.OrderListFilter{}
		if clientID > 0 {
			filter.ClientID = clientID
		}
		if userID > 0 {
			filter.UserID = userID
		}
		if orderStatusID > 0 {
			filter.OrderStatusID = orderStatusID
		}
		if request.URL.Query().Get("times_of_day") != "" {
			filter.TimesOfDayType = model.TimesOfDayType(request.URL.Query().Get("times_of_day"))
		}
		if deliveryTypeID > 0 {
			filter.DelveryTypeID = deliveryTypeID
		}

		var startDate time.Time
		startDate, _ = time.Parse(layoutISO, request.URL.Query().Get("start_date"))
		if !startDate.IsZero() {
			filter.StartDate = startDate
		}

		var endDate time.Time
		endDate, _ = time.Parse(layoutISO, request.URL.Query().Get("end_date"))
		if !endDate.IsZero() {
			filter.EndDate = endDate
		}

		orderCount, err := m.orderRepo.Count(filter)
		if err != nil {
			log.Errorf("err get list order %v", err)
			m.jsonResponseError(writer, errors.New("err get order count"), http.StatusInternalServerError)
			return
		}

		response := OrderCountRes{
			OrderCount: orderCount,
		}

		m.jsonResponse(writer, http.StatusOK, response)
	}
}

func (m *Manager) OrderStatus() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		orderStatus, err := m.orderRepo.OrderStatusList()
		if err != nil {
			log.Errorf("err get order status list %v", err)
			m.jsonResponseError(writer, errors.New("err get order status list"), http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, orderStatus)
	}
}

func (m *Manager) UpdateOrderStatus() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &UpdateOrderStatusReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, errors.New("err create order"), http.StatusBadRequest)
			return
		}

		orderID := req.OrderID
		orderStatusID := req.OrderStatusID
		var deliveryComment *string
		if req.DeliveryComment != "" {
			deliveryComment = &req.DeliveryComment
		} else {
			deliveryComment = nil
		}

		var courierID *int
		if req.CourierID != 0 {
			courierID = &req.CourierID
		} else {
			courierID = nil
		}

		// add validation
		if orderID == 0 || orderStatusID == 0 {
			m.jsonResponseError(writer, errors.New("order_id and order_status_id must be geater than 0"), http.StatusBadRequest)
			return
		}

		oldOrder, err := m.orderRepo.GetByID(orderID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error order not found"), http.StatusNotFound)
				return
			}

			log.Errorf("err get order %v", err)
			m.jsonResponseError(writer, errors.New("error get order"), http.StatusInternalServerError)
			return
		}

		updateOrderStatus, err := m.orderRepo.ChanngeOrderStatus(orderID, orderStatusID, deliveryComment, courierID)
		if err != nil {
			log.Errorf("err update order status%v", err)
			m.jsonResponseError(writer, errors.New("err update order status"), http.StatusInternalServerError)
			return
		}

		// get order list after update
		newOrder, err := m.orderRepo.GetByID(orderID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error order not found"), http.StatusNotFound)
				return
			}

			log.Errorf("err get order %v", err)
			m.jsonResponseError(writer, errors.New("error get order"), http.StatusInternalServerError)
			return
		}

		bitOrderID := newOrder.BitOrderID
		if &bitOrderID != nil && bitOrderID != 0 {
			// Connect to the Bit24 table
			db, err := m.B24Connect()
			if err != nil {
				log.Errorf("b24 connect error%v", err)
				m.jsonResponseError(writer, errors.New("b24 connect error"), http.StatusInternalServerError)
				return
			}

			defer db.Close()
			// update order status
			updateStatusErr := updateBitOrderStatus(db, bitOrderID, newOrder.OrderStatusID)
			if updateStatusErr != nil {
				m.jsonResponseError(writer, errors.New("faild order status to bit24"), http.StatusInternalServerError)
				return
			}
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		// add order status history after changed
		err = m.changedHistory(oldOrder, newOrder, currentUser.ID)
		if err != nil {
			m.jsonResponseError(writer, errors.New("error creating history"), http.StatusInternalServerError)
		}

		m.jsonResponse(writer, http.StatusOK, updateOrderStatus)
	}
}

func (m *Manager) MultiUpdateOrderStatus() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &MultiUpdateOrderStatusReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, errors.New("error parsing request"), http.StatusBadRequest)
			return
		}

		orderIDs := req.OrderIDs
		orderStatusID := req.OrderStatusID
		var courierID *int

		var updateResults []interface{} // To store the results of the updates
		for _, orderID := range orderIDs {
			// Get the old order details
			oldOrder, err := m.orderRepo.GetByID(orderID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					m.jsonResponseError(writer, errors.New("order not found"), http.StatusNotFound)
					return
				}
				log.Errorf("error getting order %v: %v", orderID, err)
				m.jsonResponseError(writer, errors.New("error getting order"), http.StatusInternalServerError)
				return
			}
			//
			if req.CourierID != 0 {
				courierID = &req.CourierID
			} else {
				courierID = oldOrder.CourierID
			}

			// Update the order status (assuming orderStatusID, deliveryComment, and courierID are defined)
			updateOrderStatus, err := m.orderRepo.MultiChanngeOrderStatus(orderID, orderStatusID, courierID)
			if err != nil {
				log.Errorf("error updating order status %v: %v", orderID, err)
				m.jsonResponseError(writer, errors.New("error updating order status"), http.StatusInternalServerError)
				return
			}

			// Get the new order details after update
			newOrder, err := m.orderRepo.GetByID(orderID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					m.jsonResponseError(writer, errors.New("order not found"), http.StatusNotFound)
					return
				}
				log.Errorf("error getting order %v: %v", orderID, err)
				m.jsonResponseError(writer, errors.New("error getting order"), http.StatusInternalServerError)
				return
			}

			// Update Bit24 status if necessary
			bitOrderID := newOrder.BitOrderID
			if bitOrderID != 0 {
				db, err := m.B24Connect()
				if err != nil {
					log.Errorf("B24 connect error: %v", err)
					m.jsonResponseError(writer, errors.New("B24 connect error"), http.StatusInternalServerError)
					return
				}
				defer db.Close()

				updateStatusErr := updateBitOrderStatus(db, bitOrderID, newOrder.OrderStatusID)
				if updateStatusErr != nil {
					m.jsonResponseError(writer, errors.New("failed to update order status in Bit24"), http.StatusInternalServerError)
					return
				}
			}

			// Get the current user
			currentUser, errGetUser := m.currentUser(request)
			if errGetUser != nil {
				log.Error(errGetUser)
				m.jsonResponseError(writer, errors.New("internal error"), http.StatusInternalServerError)
				return
			}

			// Add order status history after change
			err = m.changedHistory(oldOrder, newOrder, currentUser.ID)
			if err != nil {
				m.jsonResponseError(writer, errors.New("error creating history"), http.StatusInternalServerError)
				return
			}

			// Store the update result
			updateResults = append(updateResults, updateOrderStatus)
		}

		// Respond with all update results
		m.jsonResponse(writer, http.StatusOK, updateResults)
	}
}

func (m *Manager) OrderSource() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		orderSource, err := m.orderRepo.OrderSourceList()
		if err != nil {
			log.Errorf("err get order status list %v", err)
			m.jsonResponseError(writer, errors.New("err get order source list"), http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, orderSource)
	}
}

func (m *Manager) OrderDeliveryType() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		orderDeliveryType, err := m.orderRepo.OrderDeliveryTypeList()
		if err != nil {
			log.Errorf("err get order delivery type list %v", err)
			m.jsonResponseError(writer, errors.New("err get order delivery type list"), http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, orderDeliveryType)
	}
}

func (m *Manager) UpdateOrderComment() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &UpdateOrderCommentReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, errors.New("err create order"), http.StatusBadRequest)
			return
		}

		orderID := req.OrderID
		orderComment := req.Comment

		if orderID == 0 || orderComment == "" {
			m.jsonResponseError(writer, errors.New("order_id and comment must be geater than 0"), http.StatusBadRequest)
			return
		}

		oldOrder, err := m.orderRepo.GetByID(orderID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error order not found"), http.StatusNotFound)
				return
			}

			log.Errorf("err get order %v", err)
			m.jsonResponseError(writer, errors.New("error get order"), http.StatusInternalServerError)
			return
		}

		updateOrderComment, err := m.orderRepo.ChanngeOrderComment(orderID, orderComment)
		if err != nil {
			log.Errorf("err update order status%v", err)
			m.jsonResponseError(writer, errors.New("err update order status"), http.StatusInternalServerError)
			return
		}

		// get order list after update
		newOrder, err := m.orderRepo.GetByID(orderID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error order not found"), http.StatusNotFound)
				return
			}

			log.Errorf("err get order %v", err)
			m.jsonResponseError(writer, errors.New("error get order"), http.StatusInternalServerError)
			return
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		// add order status history after changed
		err = m.changedHistory(oldOrder, newOrder, currentUser.ID)
		if err != nil {
			m.jsonResponseError(writer, errors.New("error creating history"), http.StatusInternalServerError)
		}

		m.jsonResponse(writer, http.StatusOK, updateOrderComment)
	}
}
