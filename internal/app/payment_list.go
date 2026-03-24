package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
)

// PaymentList
// @Tags payments
// @Description payments list
// @Produce  json
// @Param page path int false "page number"
// @Param page_limit path int false "page items limit"
// @Param payment_type_id path int false "payment type_id"
// @Param start_date path int false "start date format: 2006-01-02"
// @Param end_date path int false "end date format: 2006-01-02"
// @Param manager_id path int false "manger id "
// @Param client_id path int false "client id "
// @Success 200 {object} []Payment
// @Router /payments [get]
// @Security     ApiKeyAuth

type UpdateClientReq struct {
	Amount        int    `json:"amount"`
	ClientId      int    `json:"client_id"`
	DecorCost     int    `json:"decor_cost"`
	Delivery      int    `json:"delivery_cost"`
	Comment       string `json:"comment"`
	PaymentTypeId int    `json:"payment_type_id"`
	StoreID       int    `json:"store_id"`
	BankOrderID   string `json:"bank_order_id"`
}

type MultiUpdateClientReq struct {
	Sum           int    `json:"sum"`
	Amount        int    `json:"amount"`
	ClientId      int    `json:"client_id"`
	DecorCost     int    `json:"decor_cost"`
	Delivery      int    `json:"delivery_cost"`
	Comment       string `json:"comment"`
	PaymentTypeId int    `json:"payment_type_id"`
	StoreID       int    `json:"store_id"`
	BankOrderID   string `json:"bank_order_id"`
}

type PaymentVendorReq struct {
	Amount        int `json:"amount"`
	ClientId      int `json:"client_id"`
	BouquetID     int `json:"bouquet_id"`
	PaymentTypeId int `json:"payment_type_id"`
	StoreID       int `json:"store_id"`
}

type GetPaymentVendorReq struct {
	BouquetID int `json:"bouquet_id"`
}

type VendoTekReq struct {
	BouquetID int `json:"bouquet_id"`
	PaymentID int `json:"payment_id"`
}

func (m *Manager) PaymentList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		page, _ := strconv.Atoi(request.URL.Query().Get("page"))
		pageLimit, _ := strconv.Atoi(request.URL.Query().Get("page_limit"))
		clientID, _ := strconv.Atoi(request.URL.Query().Get("client_id"))
		managerID, _ := strconv.Atoi(request.URL.Query().Get("manager_id"))

		filter := &repository.PaymentListFilter{
			Limit: 25,
			Page:  1,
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
		if managerID > 0 {
			filter.ManagerID = managerID
		}

		if request.URL.Query().Get("payment_type_id") != "" {
			paymentTypeID, _ := strconv.Atoi(request.URL.Query().Get("payment_type_id"))
			filter.PaymentTypeID = paymentTypeID
		}

		if request.URL.Query().Get("store_id") != "" {
			storeID, _ := strconv.Atoi(request.URL.Query().Get("store_id"))
			filter.StoreID = storeID
		}

		if request.URL.Query().Get("bouquet_id") != "" {
			BouquetID, _ := strconv.Atoi(request.URL.Query().Get("bouquet_id"))
			filter.BouquetID = BouquetID
		}

		if request.URL.Query().Get("close_payment") == "true" {
			filter.ClosePayment = true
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
		//
		payments, err := m.paymentRepo.List(filter, orderBy)
		if err != nil {
			log.Errorf("err get payment list %v", err)
			m.jsonResponseError(writer, errors.New("err get list payment"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, payments)
	}
}
func (m *Manager) MultiUpdateClientPayment() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()
		var requests []MultiUpdateClientReq
		decoder := json.NewDecoder(request.Body)
		if err := decoder.Decode(&requests); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal error"), http.StatusInternalServerError)
			return
		}

		var responseData []map[string]interface{}
		var hasErrors bool
		var lastError error

		for _, req := range requests {
			// 1st create Payment with minus Sum (only if Sum != 0)
			var createdPayment *model.Payment
			if req.Sum != 0 {
				payment := &model.Payment{
					PaymentTypeID:           req.PaymentTypeId,
					Amount:                  -req.Sum,
					ClientID:                nilIfZero(req.ClientId),
					Comment:                 req.Comment,
					CreatedByID:             currentUser.ID,
					StoreID:                 req.StoreID,
					PaymentTypeBeforeRefund: nil,
					BankOrderID:             req.BankOrderID,
					CreatedAt:               time.Now(),
				}

				var err error
				createdPayment, err = tx.PaymentRepo.Create(payment)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				if req.ClientId == 0 {
					m.jsonResponseError(writer, errors.New("client ID is required"), http.StatusInternalServerError)
					return
				}

				client, err := tx.ClientRepo.GetByID(req.ClientId)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				bill := &model.BillHistory{
					ClientID:  client.ID,
					Bill:      client.Bill,
					PaymentID: createdPayment.ID,
					CreatedAt: time.Now(),
				}

				_, err = tx.BillHistoryRepo.Create(bill)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				client.Bill += -req.Sum
				err = tx.ClientRepo.UpdateClientBalance(client)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}
			}

			// 2nd Create payment with received Amount, add is_close (only if PaymentTypeId != 17 (bank))
			if req.PaymentTypeId != 17 {
				payment := &model.Payment{
					PaymentTypeID:           req.PaymentTypeId,
					Amount:                  req.Amount,
					ClientID:                nilIfZero(req.ClientId),
					Comment:                 req.Comment,
					CreatedByID:             currentUser.ID,
					StoreID:                 req.StoreID,
					PaymentTypeBeforeRefund: nil,
					BankOrderID:             req.BankOrderID,
					ClosePayment:            true, // add is_close =true when create 2nd payment
					CreatedAt:               time.Now(),
				}

				var err error
				createdPayment, err = tx.PaymentRepo.Create(payment)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				if req.ClientId == 0 {
					m.jsonResponseError(writer, errors.New("client ID is required"), http.StatusInternalServerError)
					return
				}

				client, err := tx.ClientRepo.GetByID(req.ClientId)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				bill := &model.BillHistory{
					ClientID:  client.ID,
					Bill:      client.Bill,
					PaymentID: createdPayment.ID,
					CreatedAt: time.Now(),
				}

				billHistory, err := tx.BillHistoryRepo.Create(bill)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				client.Bill += req.Amount
				err = tx.ClientRepo.UpdateClientBalance(client)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				responseData = append(responseData, map[string]interface{}{
					"success": true,
					"client":  client,
					"payment": createdPayment,
					"bill":    billHistory,
				})
			} else {
				// For bank payment (PaymentTypeId == 17), only create 1st payment
				responseData = append(responseData, map[string]interface{}{
					"success": true,
					"message": "Bank payment created (2nd payment skipped for bank type)",
				})
			}
		}

		if hasErrors {
			if err := tx.Rollback(); err != nil {
				log.Errorf("error rolling back transaction: %v", err)
			}
			m.jsonResponseError(writer, lastError, http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, map[string]interface{}{
			"success": true,
			"count":   len(requests),
			"results": responseData,
			"errors":  hasErrors,
		})
	}
}
func (m *Manager) UpdateClientPayment() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()
		req := &UpdateClientReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("error decoding request"), http.StatusBadRequest)
			return
		}
		//get current user
		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}
		// Create payment
		payment := &model.Payment{
			PaymentTypeID:           req.PaymentTypeId,
			Amount:                  req.Amount,
			ClientID:                nilIfZero(req.ClientId),
			Comment:                 req.Comment,
			CreatedByID:             currentUser.ID,
			StoreID:                 req.StoreID,
			PaymentTypeBeforeRefund: nil,
			BankOrderID:             req.BankOrderID,
			CreatedAt:               time.Now(),
		}

		createdPayment, err := tx.PaymentRepo.Create(payment)
		if err != nil {
			log.Errorf("error creating payment: %v", err)
			m.jsonResponseError(writer, errors.New("error creating payment"), http.StatusInternalServerError)
			return
		}

		// update bank payment in bank_payment table

		paymentTypes, err := tx.PaymentTypeRepo.GetByID(req.PaymentTypeId)
		if err != nil {
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		// VT payment
		deviceIP := paymentTypes.DeviceIp
		Vat := paymentTypes.Vat
		if deviceIP != "" && Vat != "" {
			ID := m.generateID()

			err = m.VendorPayment(ID, deviceIP, Vat, req.Amount)
			if err != nil {
				log.Errorf("err create vendortek %v", err)
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
			status, err := m.getVendoTk(ID)
			if err != nil {
				log.Errorf("err create vendortek %v", err)
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}

			maxRetries := 50 // Set a maximum number of retries
			retryCount := 0
			for (status == "wait_for_card" || status == "created") && retryCount < maxRetries {
				// select {
				// case <-ctx.Done():
				// 	// Handle cancellation
				// 	log.Infof("Operation cancelled")
				// 	_ = tx.Rollback()
				// 	m.jsonResponseError(writer, fmt.Errorf("operation cancelled"), http.StatusRequestTimeout)
				// 	return
				// default:
				// Optionally, you can add a delay here to avoid hammering the server
				time.Sleep(2 * time.Second) // Wait for 2 seconds before retrying

				status, err = m.getVendoTk(ID)
				if err != nil {
					log.Errorf("err during retry %v", err)
					_ = tx.Rollback()
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				retryCount++
				// }
			}

			// Check the final status after retries
			if status == "wait_for_card" {
				// Handle the case where the status is still "wait_for_card" after max retries
				log.Errorf("status still 'wait_for_card' after %d retries", maxRetries)
				_ = tx.Rollback()
				m.jsonResponseError(writer, fmt.Errorf("status still 'wait_for_card' after retries"), http.StatusInternalServerError)
				return
			}

			if status == "fail" {
				// Handle the case where the status is still "wait_for_card" after max retries
				log.Errorf("status is fail")
				_ = tx.Rollback()
				m.jsonResponseError(writer, fmt.Errorf("status is fail"), http.StatusInternalServerError)
				return
			}

			vendoTek := &model.VendoTek{
				ID:        ID,
				BizID:     createdPayment.ID,
				Type:      "payments",
				Status:    status,
				CreatedAt: time.Now(),
			}

			_, err = tx.BouquetRepo.CreateVendoTK(vendoTek)
			if err != nil {
				log.Errorf("err create bouquet %v", err)
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
		}

		// Bank Payment
		if &req.BankOrderID != nil && req.BankOrderID != "" {
			existBank, err := tx.BankRepo.ExistsByBankOrderID(req.BankOrderID)
			if err != nil {
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}

			if existBank {
				m.jsonResponseError(writer, errors.New("Bank Payment is created already."), http.StatusInternalServerError)
				return
			}
		}

		if req.ClientId != 0 {
			// Get client by ID
			client, err := tx.ClientRepo.GetByID(req.ClientId)
			if err != nil {
				log.Errorf("error getting client by ID: %v", err)
				m.jsonResponseError(writer, errors.New("error getting client by ID"), http.StatusInternalServerError)
				return
			}

			// get latest payment after create new payment
			LatestPayment, err := tx.PaymentRepo.GetLatestPayment()
			if err != nil {
				log.Errorf("err create bouquet %v", err)
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}

			// create bill info
			bill := &model.BillHistory{
				ClientID:  client.ID,
				Bill:      client.Bill,
				PaymentID: LatestPayment.ID,
				CreatedAt: time.Now(),
			}

			billHistory, err := tx.BillHistoryRepo.Create(bill)
			if err != nil {
				log.Errorf("error creating of bill history: %v", err)
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}

			// Update client's balance and other information
			client.Bill += req.Amount

			// Save the updated client information
			err = tx.ClientRepo.UpdateClientBalance(client)
			if err != nil {
				log.Errorf("error updating client balance: %v", err)
				m.jsonResponseError(writer, errors.New("error updating client balance"), http.StatusInternalServerError)
				return
			}

			if err := tx.Commit(); err != nil {
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
			// m.jsonResponse(writer, http.StatusOK, PaymentsToJSON(client))
			m.jsonResponse(writer, http.StatusOK, map[string]interface{}{
				"client":  client,
				"payment": createdPayment,
				"bill":    billHistory,
			})
		} else {

			m.jsonResponseError(writer, errors.New("Please choose client."), http.StatusInternalServerError)
			return
			// if err := tx.Commit(); err != nil {
			// 	m.jsonResponseError(writer, err, http.StatusInternalServerError)
			// 	return
			// }

			// m.jsonResponse(writer, http.StatusOK, map[string]interface{}{
			// 	"payment": createdPayment,
			// })
		}
	}
}
func (m *Manager) GetPaymentVendor() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		bouquetID, err := strconv.Atoi(params.ByName("bouquet_id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		Vendor, err := m.paymentRepo.GetByBouquetID(bouquetID)
		if err != nil {
			if err != nil {
				if err.Error() == "record not found" {
					m.jsonResponse(writer, http.StatusOK, map[string]interface{}{})
					return
				}
				m.jsonResponseError(writer, err, http.StatusBadRequest)
				return
			}
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, Vendor)
	}
}

func (m *Manager) PaymentVendor() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()
		req := &PaymentVendorReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("error decoding request"), http.StatusBadRequest)
			return
		}
		//get current user
		// currentUser, errGetUser := m.currentUser(request)
		// if errGetUser != nil {
		// 	log.Error(errGetUser)
		// 	m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
		// 	return
		// }

		// check exist bouquet_id in vendortek
		_, err := m.paymentRepo.GetByBouquetID(req.BouquetID)
		if err != nil {
			if err.Error() != "record not found" {
				m.jsonResponseError(writer, errors.New("this bouquet id is created already."), http.StatusInternalServerError)
				return
			}
		}
		// Create payment
		payment := &model.Payment{
			PaymentTypeID: req.PaymentTypeId,
			Amount:        req.Amount,
			ClientID:      nilIfZero(req.ClientId),
			BouquetID:     req.BouquetID,
			// CreatedByID:             currentUser.ID,
			CreatedByID:             1,
			StoreID:                 req.StoreID,
			PaymentTypeBeforeRefund: nil,
			CreatedAt:               time.Now(),
		}

		paymentTypes, err := tx.PaymentTypeRepo.GetByID(req.PaymentTypeId)
		if err != nil {
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		deviceIP := paymentTypes.DeviceIp
		Vat := paymentTypes.Vat
		if deviceIP != "" && Vat != "" {
			ID := m.generateID()

			err = m.VendorPayment(ID, deviceIP, Vat, req.Amount)
			if err != nil {
				log.Errorf("err create vendortek %v", err)
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
			status, err := m.getVendoTk(ID)
			if err != nil {
				log.Errorf("err create vendortek %v", err)
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}

			maxRetries := 50 // Set a maximum number of retries
			retryCount := 0
			for (status == "wait_for_card" || status == "created" || status == "in_progress") && retryCount < maxRetries {
				// select {
				// case <-ctx.Done():
				// 	// Handle cancellation
				// 	log.Infof("Operation cancelled")
				// 	_ = tx.Rollback()
				// 	m.jsonResponseError(writer, fmt.Errorf("operation cancelled"), http.StatusRequestTimeout)
				// 	return
				// default:
				// Optionally, you can add a delay here to avoid hammering the server
				time.Sleep(2 * time.Second) // Wait for 2 seconds before retrying

				status, err = m.getVendoTk(ID)
				if err != nil {
					log.Errorf("err during retry %v", err)
					_ = tx.Rollback()
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				retryCount++
				// }
			}

			// Check the final status after retries
			if status == "wait_for_card" || status == "in_progress" {
				// Handle the case where the status is still "wait_for_card" after max retries
				log.Errorf("status still 'wait_for_card' after %d retries", maxRetries)
				_ = tx.Rollback()
				m.jsonResponseError(writer, fmt.Errorf("status still 'wait_for_card' after retries"), http.StatusInternalServerError)
				return
			}

			if status == "fail" {
				// Handle the case where the status is still "wait_for_card" after max retries
				log.Errorf("status is fail")
				_ = tx.Rollback()
				m.jsonResponseError(writer, fmt.Errorf("status is fail"), http.StatusInternalServerError)
				return
			}

			if status == "completed" {
				createdPayment, err := tx.PaymentRepo.Create(payment)
				if err != nil {
					_ = tx.Rollback()
					log.Errorf("error creating payment: %v", err)
					m.jsonResponseError(writer, errors.New("error creating payment"), http.StatusInternalServerError)
					return
				}

				vendoTek := &model.VendoTek{
					ID:        ID,
					BizID:     createdPayment.ID,
					Type:      "payments",
					Status:    status,
					CreatedAt: time.Now(),
				}

				_, err = m.bouquetRepo.CreateVendoTK(vendoTek)
				if err != nil {
					log.Errorf("err create bouquet %v", err)
					_ = tx.Rollback()
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				if req.ClientId != 0 {
					// Get client by ID
					client, err := tx.ClientRepo.GetByID(req.ClientId)
					if err != nil {
						log.Errorf("error getting client by ID: %v", err)
						m.jsonResponseError(writer, errors.New("error getting client by ID"), http.StatusInternalServerError)
						return
					}

					// create bill info
					bill := &model.BillHistory{
						ClientID:  client.ID,
						Bill:      client.Bill,
						PaymentID: createdPayment.ID,
						CreatedAt: time.Now(),
					}

					billHistory, err := tx.BillHistoryRepo.Create(bill)
					if err != nil {
						log.Errorf("error creating of bill history: %v", err)
						m.jsonResponseError(writer, err, http.StatusInternalServerError)
						return
					}

					// Update client's balance and other information
					client.Bill += req.Amount

					// Save the updated client information
					err = tx.ClientRepo.UpdateClientBalance(client)
					if err != nil {
						log.Errorf("error updating client balance: %v", err)
						m.jsonResponseError(writer, errors.New("error updating client balance"), http.StatusInternalServerError)
						return
					}

					if err := tx.Commit(); err != nil {
						m.jsonResponseError(writer, err, http.StatusInternalServerError)
						return
					}
					// m.jsonResponse(writer, http.StatusOK, PaymentsToJSON(client))
					m.jsonResponse(writer, http.StatusOK, map[string]interface{}{
						"client":  client,
						"payment": createdPayment,
						"bill":    billHistory,
					})
				} else {

					if err := tx.Commit(); err != nil {
						m.jsonResponseError(writer, err, http.StatusInternalServerError)
						return
					}

					m.jsonResponse(writer, http.StatusOK, map[string]interface{}{
						"payment": createdPayment,
					})
				}
			}
		}
	}
}

func (m *Manager) GetVendoTekHistory() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()
		req := &VendoTekReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("error decoding request"), http.StatusBadRequest)
			return
		}

		var bizID int
		var types string
		bouquetID := req.BouquetID
		paymentID := req.PaymentID
		bizID = bouquetID
		types = "bouquets"
		// get vendotek data from go table
		vendo, err := tx.BouquetRepo.GetVendoTK(bizID, types)
		if err != nil {
			if err.Error() == "record not found" {
				// If record not found, try using paymentID
				bizID = paymentID
				types = "payments"

				// Try to get vendotek data again using paymentID
				vendo, err = tx.BouquetRepo.GetVendoTK(bizID, types)
				if err != nil {
					_ = tx.Rollback()
					log.Errorf("error fetching vendoTek with paymentID: %v", err)
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}
			} else {
				// For other errors, rollback and return the error
				_ = tx.Rollback()
				log.Errorf("error fetching vendoTek with bouquetID: %v", err)
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
		}

		// get vendoTek using API
		vendoTekData, err := m.getVendoTkAll(vendo.ID)
		if err != nil {
			_ = tx.Rollback()
			log.Errorf("error fetching vendoTek: %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, vendoTekData)
	}
}
func nilIfZero(value int) *int {
	if value == 0 {
		return nil
	}
	return &value
}
