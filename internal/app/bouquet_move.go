package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"gitlab.com/mgpapikyan/fsongo/internal/config"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
	"gorm.io/gorm"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
)

type BouquetMoveRequest struct {
	ClientID int    `json:"client_id"`
	Comment  string `json:"comment"`
}

// BouquetMove
// @Tags bouquets
// @Description move bouquet to another client
// @Param message body BouquetMoveRequest true "bouquet move to another client"
// @Accept  json
// @Produce  json
// @Param id path int true "bouquet id"
// @Success 200 {object} Bouquet
// @Router /bouquets/{id}/move [post]
// @Security     ApiKeyAuth
func (m *Manager) BouquetMove() httprouter.Handle {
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

		req := &BouquetMoveRequest{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, errors.New("err update bouquet"), http.StatusBadRequest)
			return
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		tx := m.factory.Tx()

		// get payment data by bouquetID
		payment, err := m.paymentRepo.GetByID(bouquetID)
		if err != nil {
			log.Errorf("error payment database %v", err)
			m.jsonResponseError(writer, errors.New("error payment database"), http.StatusInternalServerError)
			return
		}

		//get current and new client name
		currentClient, err := m.clientRepo.GetByID(*payment.ClientID)
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("error get current client"), http.StatusInternalServerError)
			return
		}
		newClient, err := m.clientRepo.GetByID(int(req.ClientID))
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("error get new client"), http.StatusInternalServerError)
			return
		}

		if currentClient.ID == newClient.ID {
			m.jsonResponseError(writer, errors.New("client is the same. please select another client."), http.StatusInternalServerError)
			return
		}

		refundPayment := &model.Payment{
			PaymentTypeID:           config.RefundPayment, // paymentID = 8 return payment  (Возврат)
			Amount:                  -payment.Amount,
			Comment:                 "Автоматический возврат при смене клиента с " + currentClient.Name + " на " + newClient.Name,
			BouquetID:               payment.BouquetID,
			ClientID:                payment.ClientID,
			Client:                  payment.Client,
			CreatedByID:             payment.CreatedByID,
			StoreID:                 payment.StoreID,
			PaymentTypeBeforeRefund: &payment.PaymentTypeID,
		}

		if payment.PaymentTypeID == config.ToBalance { // paymentID = 1 balance payment (На баланс)
			// client limit validation
			if newClient != nil {
				if -newClient.Bill-payment.Amount >= newClient.Limit && newClient.Limit != 0 {
					m.jsonResponseError(writer, errors.New("limited client"), http.StatusInternalServerError)
					return
				}
			}
		}

		if _, err := m.paymentRepo.Create(refundPayment); err != nil {
			log.Errorf("error payment creating %v", err)
			m.jsonResponseError(writer, errors.New("error payment creating"), http.StatusInternalServerError)
			return
		}

		// get latest payment after create new payment
		LatestPayment, err := m.paymentRepo.GetLatestPayment()
		if err != nil {
			log.Errorf("err create bouquet %v", err)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		// bill history of current client
		currentBillHistory := &model.BillHistory{
			ClientID:  currentClient.ID,
			Bill:      currentClient.Bill,
			PaymentID: LatestPayment.ID,
			CreatedAt: time.Now(),
		}
		_, err = m.billHistoryRepo.Create(currentBillHistory)
		if err != nil {
			log.Errorf("err create bill history by current client %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		newClientBill := newClient.Bill

		// change client's bill when refund
		if payment.PaymentTypeID == config.ToBalance {
			// change balance of current client balance
			currentClient.Bill -= payment.Amount

			// Save the updated client information
			err = m.clientRepo.UpdateClientBalance(currentClient)
			if err != nil {
				log.Errorf("error updating current client balance: %v", err)
				m.jsonResponseError(writer, errors.New("error updating client balance"), http.StatusInternalServerError)
				return
			}

			// add balance to new client
			newClient.Bill += payment.Amount
			err = m.clientRepo.UpdateClientBalance(newClient)
			if err != nil {
				log.Errorf("error updating new client balance: %v", err)
				m.jsonResponseError(writer, errors.New("error updating client balance"), http.StatusInternalServerError)
				return
			}
		}

		if err := m.moveBouquet(currentUser, tx, req, bouquet); err != nil {
			if errR := tx.Rollback(); errR != nil {
				log.Errorf("error move bouquet, rollback tx %v", errR)
			}
			log.Errorf("error move bouquet %v", err)
			m.jsonResponseError(writer, errors.New("err move bouquet"), http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(); err != nil {
			log.Errorf("error move commit bouquet %v", err)
			m.jsonResponseError(writer, errors.New("err revert bouquet"), http.StatusInternalServerError)
			return
		}

		// get latest payment after create new payment
		LatestPaymentByNew, err := m.paymentRepo.GetLatestPayment()
		if err != nil {
			log.Errorf("err create bouquet %v", err)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}
		// bill history of new client
		newBillHistory := &model.BillHistory{
			ClientID:  newClient.ID,
			Bill:      newClientBill,
			PaymentID: LatestPaymentByNew.ID,
			CreatedAt: time.Now(),
		}
		_, err = m.billHistoryRepo.Create(newBillHistory)
		if err != nil {
			log.Errorf("err create bill history by new client %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, bouquet)
	}
}

func (m *Manager) moveBouquet(currentUser *model.User, tx *repository.TxFactory, req *BouquetMoveRequest, bouquet *model.Bouquet) error {
	bouquet.IsActive = false
	bouquet.UpdatedAt = time.Now()
	for _, bouquetPayment := range bouquet.Payments {
		if bouquetPayment.PaymentType != nil {
			if bouquetPayment.PaymentType.ID == 1 { // balance
				bouquet.Client.Bill += bouquetPayment.Amount
				if err := tx.ClientRepo.Update(bouquet.Client); err != nil {
					return fmt.Errorf("error update client bill %w", err)
				}
			}
		}
	}
	fmt.Println("Before update:", bouquet.UpdatedAt)
	if err := tx.BouquetRepo.Update(bouquet); err != nil {
		return fmt.Errorf("error update bouquet %w", err)
	}
	fmt.Println("After update:", bouquet.UpdatedAt)

	newClient, err := tx.ClientRepo.GetByID(req.ClientID)
	if err != nil {
		return fmt.Errorf("error get client %w", err)
	}

	// create new bouquet
	newBouquetModel := &model.Bouquet{
		FloristID:          bouquet.FloristID,
		OrderID:            bouquet.OrderID,
		ClientID:           newClient.ID,
		TotalCost:          bouquet.TotalCost,
		DecorPercent:       bouquet.DecorPercent,
		DecorCost:          bouquet.DecorCost,
		DeliveryCost:       bouquet.DeliveryCost,
		DeliveryComment:    bouquet.DeliveryComment,
		SalePercent:        bouquet.SalePercent,
		SumSale:            bouquet.SumSale,
		SumDecorAdditional: bouquet.SumDecorAdditional,
		Comment:            req.Comment,
		IsActive:           true,
		StoreID:            bouquet.StoreID,
		CreatedByID:        currentUser.ID,
		CreatedAt:          time.Now(),
	}

	bouquetGoods := make([]*model.BouquetGood, 0, len(bouquet.BouquetGoods))
	for _, bg := range bouquet.BouquetGoods {
		bouquetGoods = append(bouquetGoods, &model.BouquetGood{
			Count:         bg.Count,
			GoodID:        bg.GoodID,
			OriginalPrice: bg.OriginalPrice,
			CreatedAt:     time.Now(),
		})
	}

	payments := make([]*model.Payment, 0, len(bouquet.Payments))
	for _, payment := range bouquet.Payments {
		pay := &model.Payment{
			PaymentTypeID: payment.PaymentTypeID,
			PaymentType:   payment.PaymentType,
			Amount:        payment.Amount,
			ClientID:      &req.ClientID,
			Comment:       payment.Comment,
			StoreID:       payment.StoreID,
			CreatedByID:   currentUser.ID,
			CreatedAt:     time.Now(),
		}
		payments = append(payments, pay)
	}
	newBouquetModel.BouquetGoods = bouquetGoods
	newBouquetModel.Payments = payments
	if _, err := tx.BouquetRepo.Create(newBouquetModel); err != nil {
		return fmt.Errorf("error create bouquet %w", err)
	}

	return nil
}
