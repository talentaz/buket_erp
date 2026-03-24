package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

type BouquetPaymentCreateReq struct {
	FloristID          *int                 `json:"florist_id"`
	ClientID           int                  `json:"client_id"`
	OrderID            *int                 `json:"order_id"`
	OrderBouquetID     *int                 `json:"order_bouquet_id"`
	Goods              []*BouquetGoodCreate `json:"goods"`
	TotalCost          int                  `json:"total_cost"`
	DecorPercent       int                  `json:"decor_percent"`
	DecorCost          int                  `json:"decor_cost"`
	DeliveryCost       int                  `json:"delivery_cost"`
	DeliveryComment    string               `json:"delivery_comment"`
	SalePercent        int                  `json:"sale_percent"`
	SaleSum            int                  `json:"sale_sum"`
	IsPhoto            int                  `json:"is_photo"`
	Payment            *PaymentCreate       `json:"payment"`
	SecondPayment      *PaymentCreate       `json:"second_payment"`
	SumDecorAdditional int                  `json:"sum_decor_additional"`
	Comment            string               `json:"comment"`
	StoreID            int                  `json:"store_id"`
	Source             *string              `json:"source"`
}

type BouquetMultiPaymentCreateReq struct {
	FloristID          *int                 `json:"florist_id"`
	ClientID           int                  `json:"client_id"`
	BouquetCount       int                  `json:"bouquet_count"`
	OrderID            *int                 `json:"order_id"`
	OrderBouquetID     *int                 `json:"order_bouquet_id"`
	Goods              []*BouquetGoodCreate `json:"goods"`
	TotalCost          int                  `json:"total_cost"`
	DecorPercent       int                  `json:"decor_percent"`
	DecorCost          int                  `json:"decor_cost"`
	DeliveryCost       int                  `json:"delivery_cost"`
	DeliveryComment    string               `json:"delivery_comment"`
	SalePercent        int                  `json:"sale_percent"`
	SaleSum            int                  `json:"sale_sum"`
	Payment            *PaymentCreate       `json:"payment"`
	SecondPayment      *PaymentCreate       `json:"second_payment"`
	SumDecorAdditional int                  `json:"sum_decor_additional"`
	Comment            string               `json:"comment"`
	IsPhoto            int                  `json:"is_photo"`
	StoreID            int                  `json:"store_id"`
	Source             *string              `json:"source"`
}

type BouquetGoodCreate struct {
	GoodID int     `json:"good_id"`
	Count  float32 `json:"count"`
}

type PaymentCreate struct {
	PaymentTypeID int    `json:"payment_type_id"`
	Amount        int    `json:"amount"`
	Comment       string `json:"comment"`
}

type BouquetPaymentResponse struct {
	Bouquet *Bouquet
}

type BouquetMultiPaymentResponse struct {
	Bouquet []*Bouquet
}

type SaleRequest struct {
	ID       string    `json:"id"`
	Amount   float64   `json:"amount"`
	Products []Product `json:"products"`
}

type CancelRequest struct {
	Amount   float64   `json:"amount"`
	Products []Product `json:"products"`
}

type Product struct {
	Name     string  `json:"name"`
	ID       int     `json:"id"`
	Cost     float64 `json:"cost"`
	Quantity float64 `json:"quantity"`
	MarkCode string  `json:"mark_code"`
	Vat      string  `json:"vat"`
}

// BouquetPaymentCreate
// @Tags bouquets
// @Description bouquet_payment create
// @Param message body BouquetPaymentCreateReq true "Bouquet payment create req"
// @Accept  json
// @Produce  json
// @Success 200 {object} BouquetPaymentResponse
// @Router /bouquet-payment [post]
// @Security     ApiKeyAuth
var currentID int
var currentStatus string
var currentVat string
var currentTotalCost int

func (m *Manager) BouquetPaymentCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &BouquetPaymentCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("error create bouquet payment"), http.StatusInternalServerError)
			return
		}
		if err := validateBouquetPayment(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		bouquet := &model.Bouquet{
			BouquetGoods:       nil,
			TotalCost:          req.TotalCost,
			DecorPercent:       req.DecorPercent,
			DecorCost:          req.DecorCost,
			DeliveryCost:       req.DeliveryCost,
			DeliveryComment:    req.DeliveryComment,
			SalePercent:        req.SalePercent,
			SumSale:            req.SaleSum,
			OrderID:            req.OrderID,
			SumDecorAdditional: req.SumDecorAdditional,
			Comment:            req.Comment,
			IsActive:           true,
			CreatedByID:        currentUser.ID,
			CreatedBy:          currentUser,
			CreatedAt:          time.Now(),
		}

		if err := m.bouquetPaymentFillOrder(bouquet, req); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if err := m.bouquetPaymentFillFlorist(bouquet, req); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		client, err := m.bouquetPaymentFillClient(bouquet, req)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if req.Payment == nil && req.Payment.PaymentTypeID == 0 {
			m.jsonResponseError(writer, errors.New("payment not be null, or payment_type_id not equal 0"), http.StatusInternalServerError)
			return
		}

		firstPaymentType, err := m.paymentTypeRepo.GetByID(req.Payment.PaymentTypeID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("payment_type not found"), http.StatusInternalServerError)
				return
			}
			log.Error(err)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		// add money for client
		if firstPaymentType.ID == 1 && req.TotalCost == 0 { //balance
			if client == nil {
				m.jsonResponseError(writer, errors.New("err top up balance, client not found"), http.StatusNotFound)
				return
			}

			payment := &model.Payment{
				PaymentType:   firstPaymentType,
				PaymentTypeID: firstPaymentType.ID,
				Amount:        req.Payment.Amount,
				Comment:       req.Payment.Comment,
				CreatedByID:   currentUser.ID,
				StoreID:       req.StoreID,
				CreatedAt:     time.Now(),
			}
			payment.ClientID = &client.ID
			// Don't assign payment to bouquet - will create it separately after bouquet creation
			client.Bill += req.Payment.Amount

			bouquetModel, err := m.bouquetRepo.Create(bouquet)
			if err != nil {
				log.Errorf("err create bouquet %v", err)
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}

			// Create payment separately after bouquet creation
			payment.BouquetID = bouquetModel.ID
			_, err = m.paymentRepo.Create(payment)
			if err != nil {
				log.Errorf("err create payment %v", err)
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}

			if err := m.clientRepo.Update(client); err != nil {
				log.Errorf("err boquet update client %v", err)
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}

			m.jsonResponse(writer, http.StatusCreated, &BouquetPaymentResponse{
				Bouquet: BouquetToJSON(bouquetModel),
			})

			return
		}

		var secondPaymentType *model.PaymentType
		if req.SecondPayment != nil {
			secondPaymentType, err = m.paymentTypeRepo.GetByID(req.SecondPayment.PaymentTypeID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					m.jsonResponseError(writer, errors.New("payment_type not found"), http.StatusInternalServerError)
					return
				}
				log.Error(err)
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}
		}

		payments, err := m.getPayments(currentUser, client, req, firstPaymentType, secondPaymentType)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}
		// Don't assign payments to bouquet - will create them separately after bouquet creation

		goodIds := make([]int, 0)
		reqGoodIds := make(map[int]float32, 0)
		for _, good := range req.Goods {
			goodIds = append(goodIds, good.GoodID)
			reqGoodIds[good.GoodID] = good.Count
		}
		goods, err := m.goodRepo.GetByIDs(goodIds)
		if err != nil {
			log.Errorf("err get goods %v", err)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		bouquetGoods := make([]*model.BouquetGood, 0)
		for _, good := range goods {
			count, ok := reqGoodIds[good.ID]
			if !ok {
				log.Errorf("error good not equal ")
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}
			bouquetModel := &model.BouquetGood{
				Count:         count,
				GoodID:        good.ID,
				OriginalPrice: good.Price,
				CreatedAt:     time.Now(),
			}
			good.Stock = good.Stock - float32(count)
			bouquetGoods = append(bouquetGoods, bouquetModel)
		}

		bouquet.BouquetGoods = bouquetGoods
		// client limit validation
		if req.Payment.PaymentTypeID == config.ToBalance {
			if client != nil {
				if -client.Bill+req.Payment.Amount >= client.Limit && client.Limit != 0 {
					m.jsonResponseError(writer, errors.New("limited client"), http.StatusInternalServerError)
					return
				}
			}
		}

		if *req.OrderBouquetID != 0 {
			bouquet.OrderBouquetID = req.OrderBouquetID
			// update done status to true
			err := m.orderRepo.UpdateOrderBouquet(*req.OrderBouquetID)
			if err != nil {
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
		} else {
			bouquet.OrderBouquetID = nil
		}

		bouquetModel, err := m.bouquetRepo.Create(bouquet)
		if err != nil {
			log.Errorf("err create bouquet %v", err)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		// Create payments separately after bouquet creation
		for _, payment := range payments {
			payment.BouquetID = bouquetModel.ID
			_, err := m.paymentRepo.Create(payment)
			if err != nil {
				log.Errorf("err create payment %v", err)
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}
		}

		// update payment minus amount when payment id = 1 ()
		if req.Payment.PaymentTypeID == config.ToBalance {
			if _, err := m.paymentRepo.UpdateLatestPaymentAmount(req.Payment.Amount); err != nil {
				log.Errorf("error payment updating %v", err)
				m.jsonResponseError(writer, errors.New("error payment updating"), http.StatusInternalServerError)
				return
			}
		}

		//update comment in payment table
		if req.Comment != "" {
			if _, err := m.paymentRepo.UpdateComment(req.Comment); err != nil {
				log.Errorf("error payment comment %v", err)
				m.jsonResponseError(writer, errors.New("error payment comment"), http.StatusInternalServerError)
				return
			}
		}

		if client != nil {
			if req.Payment.PaymentTypeID == config.ToBalance {
				client.Bill -= req.TotalCost
			}
			if err := m.clientRepo.Update(client); err != nil {
				log.Errorf("err boquet update client %v", err)
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}
		}

		if len(goods) != 0 {
			if err := m.goodRepo.UpdateGoods(goods); err != nil {
				log.Errorf("err update goods %v", err)
				m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
				return
			}
		}

		m.jsonResponse(writer, http.StatusCreated, &BouquetPaymentResponse{
			Bouquet: BouquetToJSON(bouquetModel),
		})
	}
}

func (m *Manager) getPayments(
	currentUser *model.User,
	client *model.Client,
	req *BouquetPaymentCreateReq,
	firstPaymentType *model.PaymentType,
	secondPaymentType *model.PaymentType,
) ([]*model.Payment, error) {
	payments := make([]*model.Payment, 0)
	allSum := req.DeliveryCost + req.DecorCost
	currentClientLimit := client.Limit + allSum
	clientBill := client.Bill

	if req.Payment != nil {
		payment := &model.Payment{
			PaymentType:   firstPaymentType,
			PaymentTypeID: firstPaymentType.ID,
			Amount:        req.Payment.Amount,
			Comment:       req.Payment.Comment,
			StoreID:       req.StoreID,
			CreatedByID:   currentUser.ID,
			CreatedAt:     time.Now(),
		}
		if client != nil {
			payment.ClientID = &client.ID
		}

		payments = append(payments, payment)
		// if firstPaymentType.Code == model.BalancePaymentTypeCode && client != nil {
		// 	if clientBill-payment.Amount > 0 {
		// 		clientBill -= payment.Amount
		// 	} else if clientBill-payment.Amount < 0 {
		// 		// remove from client bill
		// 		amount := payment.Amount - client.Bill

		// 		if client.Limit >= 0 {
		// 			return nil, fmt.Errorf("client limit is greather then 0, please set client limit")
		// 		}

		// 		if client.Limit-amount < 0 {
		// 			return nil, fmt.Errorf("client bill: %d greather then limit %d", currentClientLimit+amount, client.Limit)
		// 		}
		// 		currentClientLimit = currentClientLimit - amount
		// 		clientBill -= payment.Amount
		// 	}
		// }
	}

	if req.SecondPayment != nil {
		payment := &model.Payment{
			PaymentType:   secondPaymentType,
			PaymentTypeID: secondPaymentType.ID,
			Amount:        req.SecondPayment.Amount,
			Comment:       req.SecondPayment.Comment,
			StoreID:       req.StoreID,
			CreatedByID:   currentUser.ID,
			CreatedAt:     time.Now(),
		}
		if client != nil {
			payment.ClientID = &client.ID
		}

		payments = append(payments, payment)
		if secondPaymentType.ID == 1 && client != nil { // balance
			if clientBill-payment.Amount > 0 {
				clientBill -= payment.Amount
			} else if clientBill-payment.Amount < 0 {
				// remove from client bill
				amount := payment.Amount - clientBill

				if client.Limit >= 0 {
					return nil, fmt.Errorf("client limit is greather then 0, please set client limit")
				}

				if client.Limit-amount < 0 {
					return nil, fmt.Errorf("client bill: %d greather then limit %d", currentClientLimit+amount, client.Limit)
				}
				currentClientLimit = currentClientLimit - amount
				clientBill -= payment.Amount
			}
		}
	}

	client.Bill = clientBill

	return payments, nil
}

func validateBouquetPayment(req *BouquetPaymentCreateReq) error {
	return validation.ValidateStruct(req,
		validation.Field(&req.Payment, validation.NotNil),
		//validation.Field(&req.Payment.PaymentTypeID, validation.Required, validation.Min(1)),
	)
}

func (m *Manager) bouquetPaymentFillOrder(bouquet *model.Bouquet, req *BouquetPaymentCreateReq) error {
	if req.OrderID != nil && *req.OrderID != 0 {
		order, err := m.orderRepo.GetByID(*req.OrderID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("err craete bouquet payment, order not found")
			}
			log.Error(err)
			return errors.New("err create bouquet payment internal err")
		}

		// compare order StoreID and req StoreID
		if order.StoreID != req.StoreID {
			return errors.New("order store id not equal bouquet store id")
		}

		bouquet.OrderID = req.OrderID
		bouquet.Order = order
	} else {
		bouquet.OrderID = nil
		bouquet.Order = nil
	}
	return nil
}

func (m *Manager) bouquetPaymentFillClient(bouquet *model.Bouquet, req *BouquetPaymentCreateReq) (*model.Client, error) {
	if req.ClientID == 0 {
		client, err := m.clientRepo.GetClientType(1) // get client type == individual (1)
		if err != nil {
			return nil, err
		}
		bouquet.ClientID = client.ID
		bouquet.Client = client

		return client, nil
	}

	client, err := m.clientRepo.GetByID(req.ClientID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("err craete bouquet payment, client not found")
		}
		log.Error(err)
		return nil, errors.New("err create bouquet payment get client internal err")
	}

	bouquet.ClientID = client.ID
	bouquet.Client = client

	return client, nil
}

func (m *Manager) bouquetPaymentFillFlorist(bouquet *model.Bouquet, req *BouquetPaymentCreateReq) error {
	if req.FloristID == nil || *req.FloristID == 0 {
		bouquet.FloristID = nil
		bouquet.Florist = nil
	} else {
		florist, err := m.userRepo.GetByID(*req.FloristID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("err craete bouquet payment, florist not found")
			}
			log.Error(err)
			return errors.New("err create bouquet get florist internal err")
		}

		bouquet.FloristID = req.FloristID
		bouquet.Florist = florist
	}

	return nil
}

func (m *Manager) BouquetMultiPaymentCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		// Create a cancellable context
		// ctx, cancel := context.WithCancel(request.Context())
		// defer cancel()
		// cancelFunc = cancel
		var requests []BouquetMultiPaymentCreateReq
		decoder := json.NewDecoder(request.Body)
		// Decode the JSON array into your slice
		if err := decoder.Decode(&requests); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}

		// Initialize a slice to hold the bouquet models
		var bouquetModels []*model.Bouquet

		// get loop function
		for _, reqData := range requests {
			// Use reqData.BouqueteCount to determine how many bouquet models to create
			for i := 0; i < reqData.BouquetCount; i++ {
				tx := m.factory.Tx()
				req := &BouquetPaymentCreateReq{
					FloristID:          reqData.FloristID,
					ClientID:           reqData.ClientID,
					OrderID:            reqData.OrderID,
					OrderBouquetID:     reqData.OrderBouquetID,
					Goods:              reqData.Goods,
					TotalCost:          reqData.TotalCost,
					DecorPercent:       reqData.DecorPercent,
					DecorCost:          reqData.DecorCost,
					DeliveryCost:       reqData.DeliveryCost,
					DeliveryComment:    reqData.DeliveryComment,
					SalePercent:        reqData.SalePercent,
					SaleSum:            reqData.SaleSum,
					IsPhoto:            reqData.IsPhoto,
					Payment:            reqData.Payment,
					SecondPayment:      reqData.SecondPayment,
					SumDecorAdditional: reqData.SumDecorAdditional,
					Comment:            reqData.Comment,
					StoreID:            reqData.StoreID,
					Source:             reqData.Source,
				}
				// if err := json.NewDecoder(request.Body).Decode(req); err != nil {
				// 	m.jsonResponseError(writer, errors.New("error create bouquet payment"), http.StatusInternalServerError)
				// 	return
				// }
				if err := validateBouquetPayment(req); err != nil {
					m.jsonResponseError(writer, err, http.StatusBadRequest)
					return
				}

				if req.Payment.PaymentTypeID == 1 && req.ClientID == 1 { // if client is retaill buyer, then can not choose payment_type_id = 1
					m.jsonResponseError(writer, errors.New("retail Buyer can not choose Payment_type_id == 1 "), http.StatusInternalServerError)
					return
				}
				currentUser, errGetUser := m.currentUser(request)
				if errGetUser != nil {
					log.Error(errGetUser)
					m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
					return
				}

				bouquet := &model.Bouquet{
					BouquetGoods:       nil,
					TotalCost:          req.TotalCost,
					DecorPercent:       req.DecorPercent,
					DecorCost:          req.DecorCost,
					DeliveryCost:       req.DeliveryCost,
					DeliveryComment:    req.DeliveryComment,
					SalePercent:        req.SalePercent,
					SumSale:            req.SaleSum,
					OrderID:            req.OrderID,
					SumDecorAdditional: req.SumDecorAdditional,
					Comment:            req.Comment,
					IsActive:           true,
					CreatedByID:        currentUser.ID,
					StoreID:            req.StoreID,
					CreatedBy:          currentUser,
					CreatedAt:          time.Now(),
				}

				if err := m.bouquetPaymentFillOrder(bouquet, req); err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				if err := m.bouquetPaymentFillFlorist(bouquet, req); err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				client, err := m.bouquetPaymentFillClient(bouquet, req)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				if req.Payment == nil && req.Payment.PaymentTypeID == 0 {
					m.jsonResponseError(writer, errors.New("payment not be null, or payment_type_id not equal 0"), http.StatusInternalServerError)
					return
				}

				firstPaymentType, err := m.paymentTypeRepo.GetByID(req.Payment.PaymentTypeID)
				if err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						m.jsonResponseError(writer, errors.New("payment_type not found"), http.StatusInternalServerError)
						return
					}
					log.Error(err)
					m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
					return
				}

				// add money for client table
				// if firstPaymentType.ID == 1 && req.TotalCost == 0 { // balance
				if firstPaymentType.ID == 1 { // balance
					if client == nil {
						m.jsonResponseError(writer, errors.New("err top up balance, client not found"), http.StatusNotFound)
						return
					}

					// payment := &model.Payment{
					// 	PaymentType:   firstPaymentType,
					// 	PaymentTypeID: firstPaymentType.ID,
					// 	Amount:        req.TotalCost,
					// 	Comment:       req.Payment.Comment,
					// 	StoreID:       req.StoreID,
					// 	CreatedByID:   currentUser.ID,
					// 	CreatedAt:     time.Now(),
					// }
					// payment.ClientID = &client.ID
					// bouquet.Payments = []*model.Payment{payment}
					// client.Bill += req.TotalCost
					// client.Bill -= req.TotalCost
					// err := m.VendorPayment(payment.PaymentTypeID)
					// if err != nil {
					// 	log.Errorf("err create vendortek %v", err)
					// 	_ = tx.Rollback()
					// 	m.jsonResponseError(writer, err, http.StatusInternalServerError)
					// 	return
					// }
					// bouquetModel, err := tx.BouquetRepo.Create(bouquet)
					// if err != nil {
					// 	log.Errorf("err create bouquet %v", err)
					// 	_ = tx.Rollback()
					// 	m.jsonResponseError(writer, err, http.StatusInternalServerError)
					// 	return
					// }
					// if err := tx.ClientRepo.Update(client); err != nil {
					// 	log.Errorf("err boquet update client %v", err)
					// 	_ = tx.Rollback()
					// 	m.jsonResponseError(writer, err, http.StatusInternalServerError)
					// 	return
					// }

					// m.jsonResponse(writer, http.StatusCreated, &BouquetPaymentResponse{
					// 	Bouquet: BouquetToJSON(bouquetModel),
					// })

					// return
				}

				var secondPaymentType *model.PaymentType
				if req.SecondPayment != nil {
					secondPaymentType, err = m.paymentTypeRepo.GetByID(req.SecondPayment.PaymentTypeID)
					if err != nil {
						if errors.Is(err, gorm.ErrRecordNotFound) {
							m.jsonResponseError(writer, err, http.StatusInternalServerError)
							return
						}
						log.Error(err)
						m.jsonResponseError(writer, err, http.StatusInternalServerError)
						return
					}
				}

				payments, err := m.getPayments(currentUser, client, req, firstPaymentType, secondPaymentType)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusBadRequest)
					return
				}
				// remove append from payments to bouquets (protect duplicated payments)
				//bouquet.Payments = payments

				// update done of order_bouquet and order_goods push again
				if req.OrderID != nil && *req.OrderID != 0 {
					if req.OrderBouquetID != nil && *req.OrderBouquetID != 0 {
						bouquet.OrderBouquetID = req.OrderBouquetID
						// if req.source is bouquet then update order bouquet, else update order goods
						if *req.Source == "bouquet" {
							err := tx.OrderRepo.UpdateOrderBouquet(*req.OrderBouquetID)
							if err != nil {
								_ = tx.Rollback()
								m.jsonResponseError(writer, err, http.StatusInternalServerError)
								return
							}
						} else {
							// update done of order_goods
							b, err := tx.OrderRepo.UpdateOrderGood(*req.OrderBouquetID)
							if err != nil {
								_ = tx.Rollback()
								m.jsonResponseError(writer, err, http.StatusInternalServerError)
								return
							}

							// discount goods
							if b.GoodID != nil {
								// charge back to goods stock
								good, err := m.goodRepo.GetByID(*b.GoodID)
								if err != nil {
									if errors.Is(err, gorm.ErrRecordNotFound) {
										m.jsonResponseError(writer, err, http.StatusInternalServerError)
										return
									}
								}

								good.Stock += float32(b.Count)
								if err := m.goodRepo.Update(good); err != nil {
									log.Errorf("err update good %v", err)
									m.jsonResponseError(writer, err, http.StatusInternalServerError)
									return
								}
							} else if b.SyncedBouquetID != nil {
								// source is bouquets — use SyncedBouquetID
								bouquetGoodItems, err := m.bouquetRepo.GetByBouquetID(*b.SyncedBouquetID)
								if err != nil {
									log.Errorf("failed to retrieve bouquet goods %v", err)
									m.jsonResponseError(writer, err, http.StatusInternalServerError)
									return
								}
								// charge back to goods stock
								for _, item := range bouquetGoodItems {
									item.Good.Stock += float32(b.Count * int(item.Count))
									if err := m.goodRepo.Update(item.Good); err != nil {
										log.Errorf("err update good %v", err)
										m.jsonResponseError(writer, err, http.StatusInternalServerError)
										return
									}
								}
							}
						}
					} else {
						if req.ClientID != 1 {
							_ = tx.Rollback()
							m.jsonResponseError(writer, errors.New("Please choose bouquet"), http.StatusInternalServerError)
							return
						}
					}
				} else {
					bouquet.OrderBouquetID = nil
				}

				goodIds := make([]int, 0)
				reqGoodIds := make(map[int]float32, 0)
				for _, good := range req.Goods {
					goodIds = append(goodIds, good.GoodID)
					reqGoodIds[good.GoodID] = good.Count
				}

				// get old goods for goods history and synced
				// oldGoods, err := m.goodRepo.GetByIDs(goodIds)
				// if err != nil {
				// 	log.Errorf("err get goods %v", err)
				// 	m.jsonResponseError(writer, err, http.StatusInternalServerError)
				// 	return
				// }

				goods, err := m.goodRepo.GetByIDs(goodIds)
				if err != nil {
					log.Errorf("err get goods %v", err)
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				bouquetGoods := make([]*model.BouquetGood, 0)
				for _, good := range goods {
					count, ok := reqGoodIds[good.ID]
					if !ok {
						log.Errorf("error good not equal ")
						m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
						return
					}
					if good.StoreID != req.StoreID {
						log.Errorf("error good not equal ")
						m.jsonResponseError(writer, errors.New("good's stock id is not equal with bouquets store id"), http.StatusInternalServerError)
						return
					}
					bouquetModel := &model.BouquetGood{
						Count:         count,
						GoodID:        good.ID,
						OriginalPrice: good.Price,
						CreatedAt:     time.Now(),
					}
					good.Stock = good.Stock - float32(bouquetModel.Count)
					bouquetGoods = append(bouquetGoods, bouquetModel)
				}

				bouquet.BouquetGoods = bouquetGoods
				// client limit validation
				if req.Payment.PaymentTypeID == config.ToBalance {
					if client != nil {
						if -client.Bill+req.Payment.Amount >= client.Limit && client.Limit != 0 {
							m.jsonResponseError(writer, err, http.StatusInternalServerError)
							return
						}
					}
				}

				bouquetModel, err := tx.BouquetRepo.Create(bouquet)
				if err != nil {
					_ = tx.Rollback()
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				// Create payments separately
				for _, payment := range payments {
					payment.BouquetID = bouquetModel.ID
					_, err := tx.PaymentRepo.Create(payment)
					if err != nil {
						_ = tx.Rollback()
						m.jsonResponseError(writer, err, http.StatusInternalServerError)
						return
					}
				}

				paymentTypes, err := m.paymentTypeRepo.GetByID(req.Payment.PaymentTypeID)
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				deviceIP := paymentTypes.DeviceIp
				Vat := paymentTypes.Vat
				currentVat = Vat
				currentTotalCost = req.TotalCost
				if deviceIP != "" && Vat != "" {
					currentID = m.generateID()
					ID := currentID
					err = m.VendorPayment(ID, deviceIP, Vat, req.TotalCost)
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
					currentStatus = status
					// Loop until the status is no longer "wait_for_card"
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
						ID:        ID, //show
						BizID:     bouquetModel.ID,
						Type:      "bouquets",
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
				// Add the created bouquet model to the slice
				bouquetModels = append(bouquetModels, bouquetModel)

				// update payment minus amount when payment id = 1 ()
				if req.Payment.PaymentTypeID == config.ToBalance {
					if _, err := tx.PaymentRepo.UpdateLatestPaymentAmount(req.TotalCost); err != nil {
						log.Errorf("error payment updating %v", err)
						_ = tx.Rollback()
						m.jsonResponseError(writer, err, http.StatusInternalServerError)
						return
					}
				}

				//update comment in payment table
				if req.Comment != "" {
					if _, err := tx.PaymentRepo.UpdateComment(req.Comment); err != nil {
						log.Errorf("error payment comment %v", err)
						_ = tx.Rollback()
						m.jsonResponseError(writer, err, http.StatusInternalServerError)
						return
					}
				}

				if client != nil {
					// get latest payment after create new payment
					// Use the first payment from the payments slice (already created)
					if len(payments) > 0 {
						LatestPayment := payments[0]
						// add bill history logic
						bill := &model.BillHistory{
							ClientID:  client.ID,
							Bill:      client.Bill,
							PaymentID: LatestPayment.ID,
							CreatedAt: time.Now(),
						}

						_, err = tx.BillHistoryRepo.Create(bill)
						if err != nil {
							log.Errorf("error creating of bill history: %v", err)
							_ = tx.Rollback()
							m.jsonResponseError(writer, err, http.StatusInternalServerError)
							return
						}

						if req.Payment.PaymentTypeID == config.ToBalance {
							client.Bill -= req.TotalCost

							if err := tx.ClientRepo.Update(client); err != nil {
								log.Errorf("err boquet update client %v", err)
								_ = tx.Rollback()
								m.jsonResponseError(writer, err, http.StatusInternalServerError)
								return
							}
						}
					}
				}

				if len(goods) != 0 {
					if err := tx.GoodRepo.UpdateGoods(goods); err != nil {
						log.Errorf("err update goods %v", err)
						_ = tx.Rollback()
						m.jsonResponseError(writer, err, http.StatusInternalServerError)
						return
					}
				}

				// sync goods SyncIsActive
				if currentUser.GroupID == 1 || currentUser.GroupID == 14 { // user is admin or manager
					// for i := range goods {
					// 	if i < len(oldGoods) && oldGoods[i].SyncIsActive {
					// 		m.b24SyncGoods(oldGoods[i], goods[i], currentUser)
					// 	}
					// }
				}

				if err := tx.Commit(); err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}
			}
		}

		m.jsonResponse(writer, http.StatusOK, bouquetModels)
	}
}

func (m *Manager) VendorPayment(ID int, deviceIP string, Vat string, totalCost int) error {

	// vendortek API
	saleRequest := SaleRequest{
		ID:     fmt.Sprintf("%d", ID),
		Amount: float64(totalCost),
		Products: []Product{
			{
				Name:     "bouquets" + fmt.Sprintf("%d", ID),
				ID:       ID,
				Cost:     float64(totalCost),
				Quantity: 1.0,
				MarkCode: "",
				Vat:      Vat,
			},
		},
	}

	// Convert the request body to JSON
	body, err := json.Marshal(saleRequest)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	url := deviceIP
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	//url = "http://192.168.4.173/async/cashless/sale/card"
	if err != nil {
		return fmt.Errorf("failed to make POST request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// if status is not ok, return error
		return fmt.Errorf("received non-200 response: %s", resp.Status)
	}
	// else {
	// if else, get sale info in vendotek
	// saleInfoURL := fmt.Sprintf("http://192.168.4.173/sale?id=%d", ID)
	// saleResp, err := http.Get(saleInfoURL)
	// if err != nil {
	// 	return fmt.Errorf("failed to make GET request for sale info: %w", err)
	// }
	// defer saleResp.Body.Close()

	// if saleResp.StatusCode != http.StatusOK {
	// 	return fmt.Errorf("received non-200 response for sale info: %s", saleResp.Status)
	// }

	// // Read the response body directly
	// bodyBytes, err := io.ReadAll(saleResp.Body)
	// if err != nil {
	// 	return fmt.Errorf("failed to read sale info response body: %w", err)
	// }

	// // Use a map to unmarshal the JSON response
	// var responseMap map[string]interface{}
	// if err := json.Unmarshal(bodyBytes, &responseMap); err != nil {
	// 	return fmt.Errorf("failed to unmarshal sale info response: %w", err)
	// }

	// // Check if the status is "completed"
	// if status, ok := responseMap["status"].(string); !ok || status != "completed" {
	// 	return fmt.Errorf("sale not completed, current status: %s", status)
	// }

	// }

	return nil
}

func (m *Manager) CancelBouquetPayment() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		// if cancelFunc != nil {
		// 	cancelFunc()     // Call the cancel function to stop the ongoing operation
		// 	cancelFunc = nil // Reset the cancel function

		if &currentID != nil && &currentVat != nil && &currentTotalCost != nil && &currentStatus != nil {
			// status, err := m.getVendoTk(currentID)
			// if err != nil {
			// 	log.Errorf("err create vendortek %v", err)
			// 	m.jsonResponseError(writer, err, http.StatusInternalServerError)
			// 	return
			// }
			// err := m.CancelVendorTk(currentID, currentDeviceIP, currentVat, currentTotalCost, currentStatus)
			// if err != nil {
			// 	log.Errorf("err cancel bouquet %v", err)
			// 	m.jsonResponseError(writer, err, http.StatusInternalServerError)
			// 	return
			// }
			m.jsonResponse(writer, http.StatusOK, "Operation cancelled")
		} else {
			m.jsonResponse(writer, http.StatusOK, "there is no paramas")
		}
		// } else {
		// 	m.jsonResponseError(writer, fmt.Errorf("no ongoing operation to cancel"), http.StatusBadRequest)
		// }
	}
}

func (m *Manager) CancelVendorTk(ID int, deviceIP string, Vat string, totalCost int, status string) error {
	// update status to vendotek of golang
	err := m.bouquetRepo.UpdateVendoTK(ID, status)
	if err != nil {
		return fmt.Errorf("failed to update status of vendoTek: %w", err)
	}
	if status == "completed" {
		// ID=698935, status=completed,
		url := fmt.Sprintf("http://192.168.4.173/async/cashless/reversal?id=%d", ID)
		// vendortek cancel API
		cancelRequest := CancelRequest{
			Amount: float64(totalCost),
			Products: []Product{
				{
					Name:     "bouquets" + fmt.Sprintf("%d", ID),
					ID:       ID,
					Cost:     float64(totalCost),
					Quantity: 1.0,
					MarkCode: "",
					Vat:      Vat,
				},
			},
		}

		// Convert the request body to JSON
		body, err := json.Marshal(cancelRequest)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}

		client := &http.Client{
			Timeout: 10 * time.Second,
		}

		var cancelResp *http.Response
		maxRetries := 50 // Set the maximum number of retries
		for i := 0; i < maxRetries; i++ {
			cancelResp, err = client.Post(url, "application/json", bytes.NewBuffer(body))
			if err != nil {
				// Log the error and retry
				fmt.Printf("Attempt %d: failed to make POST request: %v\n", i+1, err)
				continue // Retry the request
			}

			// Check if the response is nil
			if cancelResp == nil {
				fmt.Println("Received nil response, retrying...")
				continue // Retry the request
			}

			defer cancelResp.Body.Close()

			// Read the response body for additional context
			bodyBytes, err := io.ReadAll(cancelResp.Body)
			if err != nil {
				return fmt.Errorf("failed to read response body: %w", err)
			}

			if cancelResp.StatusCode == http.StatusOK {
				// Successful response, exit the loop
				return nil
			} else {
				// Log the non-200 response and continue to retry
				fmt.Printf("Attempt %d: received non-200 response: %s, body: %s\n", i+1, cancelResp.Status, string(bodyBytes))
			}
		}

		//  get status after reverted "completed"
		vendoStatus, err := m.getVendoTk(ID) // it's vt status by 504963. now, status is reverterd
		if err != nil {
			return fmt.Errorf("failed to update status of vendoTek: %w", err)
		}
		if vendoStatus == "reverted" {
			return nil
		} else {
			return fmt.Errorf("current stauts is: %w", vendoStatus)
		}
		// if err != nil {
		// 	return fmt.Errorf("failed to make POST request: %w", err)
		// }
		// defer resp.Body.Close()

		// update status to vendotek of golang
		err = m.bouquetRepo.UpdateVendoTK(ID, vendoStatus)
		if err != nil {
			return fmt.Errorf("failed to update status of vendoTek: %w", err)
		}
	} else if status == "wait_for_card" {
		url := fmt.Sprintf("http://192.168.4.173/async/cashless/sale/cance?id=%d", ID)
		cancelRest, err := http.Post(url, "application/json", nil)
		if err != nil {
			return fmt.Errorf("failed to make POST request: %w", err)
		}
		defer cancelRest.Body.Close()

		// Check the response status
		if cancelRest.StatusCode != http.StatusOK {
			return fmt.Errorf("received non-200 response: %s", cancelRest.Status)
		}

		// update status to vendotek of golang
		err = m.bouquetRepo.UpdateVendoTK(ID, cancelRest.Status)
		if err != nil {
			return fmt.Errorf("failed to update status of vendoTek: %w", err)
		}
		// Handle the response as needed
		return nil
	} else {
		return fmt.Errorf("status is not supported in vendoTek %s", status)
	}

	return nil
}

func (m *Manager) getVendoTk(ID int) (string, error) {
	saleInfoURL := fmt.Sprintf("http://192.168.4.173/sale?id=%d", ID)
	saleResp, err := http.Get(saleInfoURL)
	if err != nil {
		return "", fmt.Errorf("failed to make GET request for sale info: %w", err)
	}
	defer saleResp.Body.Close()

	if saleResp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("received non-200 response for sale info: %s", saleResp.Status)
	}

	// Read the response body directly
	bodyBytes, err := io.ReadAll(saleResp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read sale info response body: %w", err)
	}

	// Use a map to unmarshal the JSON response
	var responseMap map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &responseMap); err != nil {
		return "", fmt.Errorf("failed to unmarshal sale info response: %w", err)
	}

	statusStr, ok := responseMap["status"].(string)
	if !ok {
		return "", fmt.Errorf("status field is missing or not a string")
	}

	return statusStr, nil
}

func (m *Manager) getVendoTkAll(ID int) (map[string]interface{}, error) {
	saleInfoURL := fmt.Sprintf("http://192.168.4.173/sale?id=%d", ID)
	saleResp, err := http.Get(saleInfoURL)
	if err != nil {
		return nil, fmt.Errorf("failed to make GET request for sale info: %w", err)
	}
	defer saleResp.Body.Close()

	if saleResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non-200 response for sale info: %s", saleResp.Status)
	}

	// Read the response body directly
	bodyBytes, err := io.ReadAll(saleResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read sale info response body: %w", err)
	}

	// Use a map to unmarshal the JSON response
	var responseMap map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &responseMap); err != nil {
		return nil, fmt.Errorf("failed to unmarshal sale info response: %w", err)
	}

	return responseMap, nil // Return the entire map
}

func (m *Manager) generateID() int {
	now := time.Now()
	// so it's random number? you sayd that was be bouqet idu// yes not bouquet ID, because we must create sale when without bouquet
	// Use the current second and nanoseconds to create a unique ID
	// This will give you a number based on the current time
	seconds := now.Unix() % 1000000          // Get the last 6 digits of the Unix timestamp
	nanoseconds := now.Nanosecond() / 100000 // Scale down nanoseconds to fit

	// Combine seconds and nanoseconds to ensure uniqueness
	timeID := (seconds + int64(nanoseconds)) % 1000000 // Ensure it's a 6-digit number

	return int(timeID)
}

func (m *Manager) bouquetsHistory(oldBouquet *model.Bouquet, newBouquet *model.Bouquet, updatedID int) error {
	changeHistory := model.ChangeHistory{
		ChangeContents: "",
		BizID:          newBouquet.ID,
		Type:           "bouquets",
		UpdatedBy:      updatedID,
		UpdatedAt:      time.Now(),
	}

	if oldBouquet.ClientID != newBouquet.ClientID {

		var oldClientName, newClientName string

		if oldBouquet.Client != nil {
			oldClientName = oldBouquet.Client.Name
		}

		if newBouquet.Client != nil {
			newClientName = newBouquet.Client.Name
		}

		changeHistory.ChangeContents += fmt.Sprintf("Courier(%v to %v), ", oldClientName, newClientName)
	}

	if oldBouquet.TotalCost != newBouquet.TotalCost {
		changeHistory.ChangeContents += fmt.Sprintf("TotalCost (%v to %v), ", oldBouquet.TotalCost, newBouquet.TotalCost)
	}

	if changeHistory.ChangeContents != "" {
		err := m.historyRepo.CreateChangeHistory(&changeHistory)
		if err != nil {
			return err // Return the error
		}
	}

	return nil
}
