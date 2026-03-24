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
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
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

type BankReq struct {
	Amount   int    `json:"amount"`
	OrderID  int    `json:"order_id"`
	PageType string `json:"page_type"`
}

type BankOrderReq struct {
	BankOrderId string `json:"bank_order_id"`
}

func (m *Manager) PaymentBank() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &BankReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		paymentType, err := m.paymentTypeRepo.GetByID(17) //get bank token and return url
		if err != nil {
			m.jsonResponseError(writer, errors.New("error decoding request"), http.StatusBadRequest)
			return
		}

		order, err := m.orderRepo.GetByID(req.OrderID)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		if order.AlreadyPaid == true {
			m.jsonResponseError(writer, errors.New("This order is already paid."), http.StatusBadRequest)
			return
		}

		token := paymentType.BankToken
		generateID := m.generateID()
		orderNumber := fmt.Sprint(generateID)
		// returnURL := "http://k.buket-ug.ru/deliveries/"
		successUrl := paymentType.BankSuccessUrl
		failURL := paymentType.BankFailUrl
		// pageType := req.PageType
		// if pageType == "orders" {
		// 	returnURL = baseUrl
		// }
		amount := int(req.Amount * 100)

		apiURL := fmt.Sprintf("https://payment.alfabank.ru/payment/rest/register.do?token=%s&orderNumber=%s&returnUrl=%s&failUrl=%s&amount=%d",
			url.QueryEscape(token),
			url.QueryEscape(orderNumber),
			url.QueryEscape(successUrl),
			url.QueryEscape(failURL),
			amount)
		resp, err := http.Post(apiURL, "application/json", nil)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()
		// Check the response status
		if resp.StatusCode != http.StatusOK {
			m.jsonResponse(writer, resp.StatusCode, map[string]string{"error": "Failed to process payment"})
			return
		}

		// Decode the response body
		var responseData map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&responseData); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if bankOrderID, existsOrderID := responseData["orderId"]; existsOrderID && bankOrderID != nil {
			formUrl, ok := responseData["formUrl"].(string)
			if !ok {
				fmt.Printf("formUrl is not a string")
				return
			}
			bank, err := m.bankRepo.Create(&model.BankPayment{
				OrderID:     req.OrderID,
				BankOrderID: bankOrderID.(string),
				OrderNumber: generateID,
				BankUrl:     formUrl,
			})
			if err != nil {
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}

			responseData["bank"] = bank
			m.jsonResponse(writer, http.StatusOK, responseData)
			// get statue per unit time, and if status=2, then create payment
			go func() {
				err := m.CronBankStatus(bank.BankOrderID, currentUser.ID)
				if err != nil {
					// Log the error (optional: handle it as needed)
					fmt.Printf("Error in CronBankStatus: %v\n", err)
				}
			}()
		}
	}
}

func (m *Manager) PaymentQrBank() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &BankReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		paymentType, err := m.paymentTypeRepo.GetByID(17) //get bank token and return url
		if err != nil {
			m.jsonResponseError(writer, errors.New("error decoding request"), http.StatusBadRequest)
			return
		}

		order, err := m.orderRepo.GetByID(req.OrderID)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		if req.PageType != "charging" {
			if order.AlreadyPaid == true {
				m.jsonResponseError(writer, errors.New("This order is already paid."), http.StatusBadRequest)
				return
			}
		}

		token := paymentType.BankToken
		generateID := m.generateID()
		orderNumber := fmt.Sprint(generateID)
		successUrl := paymentType.BankSuccessUrl
		failURL := paymentType.BankFailUrl
		amount := int(req.Amount * 100)

		apiURL := fmt.Sprintf("https://payment.alfabank.ru/payment/rest/register.do?token=%s&orderNumber=%s&returnUrl=%s&failUrl=%s&amount=%d",
			url.QueryEscape(token),
			url.QueryEscape(orderNumber),
			url.QueryEscape(successUrl),
			url.QueryEscape(failURL),
			amount)
		resp, err := http.Post(apiURL, "application/json", nil)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()
		// Check the response status
		if resp.StatusCode != http.StatusOK {
			m.jsonResponse(writer, resp.StatusCode, map[string]string{"error": "Failed to process payment"})
			return
		}

		// Decode the response body
		var responseData map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&responseData); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if bankOrderID, existsOrderID := responseData["orderId"]; existsOrderID && bankOrderID != nil {

			// generate qr code
			qrApiURL := fmt.Sprintf("https://payment.alfabank.ru/payment/rest/sbp/c2b/qr/dynamic/get.do?token=%s&mdOrder=%s",
				url.QueryEscape(token),
				url.QueryEscape(bankOrderID.(string)),
			)
			qrResp, err := http.Post(qrApiURL, "application/json", nil)
			if err != nil {
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
			defer qrResp.Body.Close()
			// Check the response status
			if qrResp.StatusCode != http.StatusOK {
				m.jsonResponse(writer, resp.StatusCode, map[string]string{"error": "Failed to process payment"})
				return
			}

			// Decode the response body
			var qrResponseData map[string]interface{}
			if err := json.NewDecoder(qrResp.Body).Decode(&qrResponseData); err != nil {
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}

			payload, ok := qrResponseData["payload"].(string)
			if !ok {
				fmt.Printf("payload is not a string")
				return
			}

			bank, err := m.bankRepo.Create(&model.BankPayment{
				OrderID:     req.OrderID,
				BankOrderID: bankOrderID.(string),
				OrderNumber: generateID,
				BankUrl:     payload,
			})

			if req.PageType == "charging" {
				err = m.orderRepo.UpdateOrderAmount(req.OrderID, fmt.Sprint(req.Amount))
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}
			}
			qrResponseData["bank"] = bank
			m.jsonResponse(writer, http.StatusOK, qrResponseData)
		}
	}
}

func (m *Manager) CronBankStatus(bankOrderId string, UserID int) error {
	paymentType, err := m.paymentTypeRepo.GetByID(17) //get bank payment type
	if err != nil {
		return err
	}

	token := paymentType.BankToken
	apiURL := fmt.Sprintf("https://payment.alfabank.ru/payment/rest/getOrderStatusExtended.do?token=%s&orderId=%s",
		url.QueryEscape(token),
		url.QueryEscape(bankOrderId))

	// Retry logic: 10 seconds interval, maximum 10 minutes
	timeout := time.After(20 * time.Minute)
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return errors.New("timeout reached while waiting for order status to be updated. 'time' is '%s'")
		case t := <-ticker.C:
			resp, err := http.Post(apiURL, "application/json", nil)
			if err != nil {
				return err
			}
			defer resp.Body.Close()

			// Check the response status
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("failed to fetch order status, status code: %d", resp.StatusCode)
			}

			// Decode the response body
			var responseData map[string]interface{}
			if err := json.NewDecoder(resp.Body).Decode(&responseData); err != nil {
				return err
			}

			if orderNumber, existsOrderNumber := responseData["orderNumber"]; existsOrderNumber && orderNumber != nil {
				// Check if orderNumber is a string
				if orderNumberStr, ok := orderNumber.(string); ok {
					// Convert string to int
					orderNumberInt, err := strconv.Atoi(orderNumberStr)
					if err != nil {
						return err
					}

					if orderStatus, existsOrderStatus := responseData["orderStatus"]; existsOrderStatus && orderStatus != nil {
						if orderStatusInt, ok := orderStatus.(float64); ok {
							if int(orderStatusInt) == 2 {
								// check bank order id exist in payment table
								existBank, err := m.bankRepo.ExistsByBankOrderID(bankOrderId)
								if err != nil {
									return err
								}

								if existBank {
									return errors.New("Bank Payment is created already.")
								}

								// update status of bank
								orderID, errUpdateOrder := m.bankRepo.Update(orderNumberInt)
								if errUpdateOrder != nil {
									return errUpdateOrder
								}

								if orderID != 0 {
									// update already_paid to true
									err := m.orderRepo.UpdateOrderAlreadyPaid(orderID)
									if err != nil {
										return err
									}

									order, err := m.orderRepo.GetByID(orderID)
									if err != nil {
										return err
									}

									paymentAmountInfo, existsPaymentAmountInfo := responseData["paymentAmountInfo"].(map[string]interface{})
									if !existsPaymentAmountInfo {
										return errors.New("paymentAmountInfo is missing")
									}

									depositedAmount, existsDepositedAmount := paymentAmountInfo["depositedAmount"].(float64)
									if !existsDepositedAmount {
										return errors.New("depositedAmount is missing")

									}

									orderCost := int(depositedAmount) / 100 // Convert float64 to int
									err = m.UpdateBankPayment(orderCost, *order.ClientID, UserID, bankOrderId)
									if err != nil {
										// If payment already exists, that's fine - just log and return success
										if strings.Contains(err.Error(), "Bank Payment is created already") {
											fmt.Printf("Order status for order ID '%s' is Success (payment already exists)\n", bankOrderId)
											return nil
										}
										return err
									}
									fmt.Printf("Order status for order ID '%s' is Success\n", bankOrderId)
									return nil
								}
							}
						}
					}
				}
			}

			// Log that the status is not yet `2` and retry
			fmt.Printf("Order status for order ID '%s' is not '2'. 'time' is '%s'. Retrying...\n", bankOrderId, t)
		}
	}
}

func (m *Manager) UpdateBankPayment(Amount int, ClientID int, UserId int, BankOrderID string) error {
	tx := m.factory.Tx()

	// Double-check for existing payment within transaction to prevent race condition
	existBank, err := tx.BankRepo.ExistsByBankOrderID(BankOrderID)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	if existBank {
		_ = tx.Rollback()
		return errors.New("Bank Payment is created already.")
	}

	// Create payment
	payment := &model.Payment{
		PaymentTypeID:           17, //bank payment type
		Amount:                  Amount,
		ClientID:                &ClientID,
		Comment:                 "",
		CreatedByID:             UserId,
		StoreID:                 1,
		PaymentTypeBeforeRefund: nil,
		BankOrderID:             BankOrderID,
		CreatedAt:               time.Now(),
	}

	createdPayment, err := tx.PaymentRepo.Create(payment)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	if ClientID != 0 {
		// Get client by ID
		client, err := tx.ClientRepo.GetByID(ClientID)
		if err != nil {
			return err
		}

		// create bill info
		bill := &model.BillHistory{
			ClientID:  client.ID,
			Bill:      client.Bill,
			PaymentID: createdPayment.ID,
			CreatedAt: time.Now(),
		}

		_, err = tx.BillHistoryRepo.Create(bill)
		if err != nil {
			_ = tx.Rollback()
			return err
		}

		// Update client's balance and other information
		client.Bill += Amount

		// Save the updated client information
		err = tx.ClientRepo.UpdateClientBalance(client)
		if err != nil {
			return err
		}

		if err := tx.Commit(); err != nil {
			return nil
		}
	}

	return nil
}

func (m *Manager) PaymentBankStatus() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &BankOrderReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		paymentType, err := m.paymentTypeRepo.GetByID(17) // get bank payment type
		if err != nil {
			m.jsonResponseError(writer, errors.New("error decoding request"), http.StatusBadRequest)
		}

		token := paymentType.BankToken
		bankOrderId := req.BankOrderId

		apiURL := fmt.Sprintf("https://payment.alfabank.ru/payment/rest/getOrderStatusExtended.do?token=%s&orderId=%s",
			url.QueryEscape(token),
			url.QueryEscape(bankOrderId))
		resp, err := http.Post(apiURL, "application/json", nil)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()
		// Check the response status
		if resp.StatusCode != http.StatusOK {
			m.jsonResponse(writer, resp.StatusCode, map[string]string{"error": "Failed to process payment"})
			return
		}

		// Decode the response body
		var responseData map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&responseData); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, responseData)
	}
}

func (m *Manager) GetBankStatus() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &BankOrderReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		paymentType, err := m.paymentTypeRepo.GetByID(17) // get bank payment type
		if err != nil {
			m.jsonResponseError(writer, errors.New("error decoding request"), http.StatusBadRequest)
		}

		token := paymentType.BankToken
		bankOrderId := req.BankOrderId

		apiURL := fmt.Sprintf("https://payment.alfabank.ru/payment/rest/getOrderStatusExtended.do?token=%s&orderId=%s",
			url.QueryEscape(token),
			url.QueryEscape(bankOrderId))
		resp, err := http.Post(apiURL, "application/json", nil)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()
		// Check the response status
		if resp.StatusCode != http.StatusOK {
			m.jsonResponse(writer, resp.StatusCode, map[string]string{"error": "Failed to process payment"})
			return
		}

		// Decode the response body
		var responseData map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&responseData); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if orderNumber, existsOrderNumber := responseData["orderNumber"]; existsOrderNumber && orderNumber != nil {
			// Check if orderNumber is a string
			if orderNumberStr, ok := orderNumber.(string); ok {
				// Convert string to int
				orderNumberInt, err := strconv.Atoi(orderNumberStr)
				if err != nil {
					log.Errorf("error converting orderNumber to int: %v", err)
					m.jsonResponseError(writer, errors.New("invalid order number format"), http.StatusBadRequest)
					return
				}

				if orderStatus, existsOrderStatus := responseData["orderStatus"]; existsOrderStatus && orderStatus != nil {
					if orderStatusInt, ok := orderStatus.(float64); ok && int(orderStatusInt) == 2 {

						// check bank order id exist in payment table
						existBank, err := m.bankRepo.ExistsByBankOrderID(bankOrderId)
						if err != nil {
							m.jsonResponseError(writer, err, http.StatusInternalServerError)
							return
						}

						if existBank {
							m.jsonResponseError(writer, errors.New("Bank Payment is created already."), http.StatusInternalServerError)
							return
						}

						// update status of bank
						orderID, errUpdateOrder := m.bankRepo.Update(orderNumberInt)
						if errUpdateOrder != nil {
							log.Errorf("err update order %v", errUpdateOrder)
							m.jsonResponseError(writer, errors.New("err update order"), http.StatusInternalServerError)
							return
						}

						if orderID != 0 {
							// update already_paid to true
							err := m.orderRepo.UpdateOrderAlreadyPaid(orderID)
							if err != nil {
								m.jsonResponseError(writer, err, http.StatusInternalServerError)
								return
							}

							order, err := m.orderRepo.GetByID(orderID)
							if err != nil {
								m.jsonResponseError(writer, err, http.StatusInternalServerError)
								return
							}

							// Extract depositedAmount from paymentAmountInfo
							paymentAmountInfo, existsPaymentAmountInfo := responseData["paymentAmountInfo"].(map[string]interface{})
							if !existsPaymentAmountInfo {
								m.jsonResponseError(writer, errors.New("paymentAmountInfo is missing"), http.StatusBadRequest)
								return
							}

							depositedAmount, existsDepositedAmount := paymentAmountInfo["depositedAmount"].(float64)
							if !existsDepositedAmount {
								m.jsonResponseError(writer, errors.New("depositedAmount is missing"), http.StatusBadRequest)
								return
							}

							orderCost := int(depositedAmount) / 100 // Convert float64 to int
							if orderCost <= 0 {
								m.jsonResponseError(writer, errors.New("Invalid depositedAmount"), http.StatusBadRequest)
								return
							}

							currentUser, errGetUser := m.currentUser(request)
							if errGetUser != nil {
								log.Error(errGetUser)
								m.jsonResponseError(writer, err, http.StatusInternalServerError)
								return
							}

							err = m.UpdateBankPayment(orderCost, *order.ClientID, currentUser.ID, bankOrderId)
							if err != nil {
								// If payment already exists, that's fine - continue with success response
								if !strings.Contains(err.Error(), "Bank Payment is created already") {
									m.jsonResponseError(writer, err, http.StatusInternalServerError)
									return
								}
							}
						}
					}
				}
			}
		}

		// Respond with the Alfabank API response
		m.jsonResponse(writer, http.StatusOK, responseData)
	}
}
