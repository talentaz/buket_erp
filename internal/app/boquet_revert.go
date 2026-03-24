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

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
)

type BouquetRevertResponse struct{}

type RefundComment struct {
	Comment string `json:"comment"`
}

// BouquetRevert
// @Tags bouquets
// @Description revert bouquet
// @Accept  json
// @Produce  json
// @Param id path int true "bouquet id"
// @Success 200 {object} BouquetRevertResponse
// @Router /bouquets/{id}/revert [post]
// @Security     ApiKeyAuth KwangSOk?y
func (m *Manager) BouquetRevert() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		bouquetID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		tx := m.factory.Tx()
		bouquet, err := tx.BouquetRepo.GetByID(bouquetID)
		if err != nil {
			log.Errorf("err update bouquet %v", err)
			m.jsonResponseError(writer, errors.New("err revert bouquet"), http.StatusInternalServerError)
			return
		}

		if !bouquet.IsActive {
			m.jsonResponseError(writer, errors.New("Bouquet already refunded!"), http.StatusInternalServerError)
			return
		}

		bouquet.UpdatedAt = time.Now()

		if err := m.revertBouquet(bouquet, tx); err != nil {
			if errR := tx.Rollback(); errR != nil {
				log.Errorf("error revert bouquet, rollback tx %v", errR)
			}
			log.Errorf("error revert bouquet %v", err)
			m.jsonResponseError(writer, errors.New("err revert bouquet"), http.StatusInternalServerError)
			return
		}

		// get paymentdata by bouquetID
		payment, err := tx.PaymentRepo.GetByID(bouquetID)
		if err != nil {
			_ = tx.Rollback()
			log.Errorf("error payment database %v", err)
			m.jsonResponseError(writer, errors.New("error payment database"), http.StatusInternalServerError)
			return
		}

		// update is-refund to payment_id
		if err := tx.PaymentRepo.UpdateIsRefund(payment.ID); err != nil {
			_ = tx.Rollback()
			log.Errorf("error updating is_refund flag: %v", err)
			m.jsonResponseError(writer, errors.New("error updating is_refund flag"), http.StatusInternalServerError)
			return
		}

		// create payment data (refund)
		req := &RefundComment{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("error request parameters"), http.StatusInternalServerError)
			return
		}

		// get payment types
		paymentTypes, err := tx.PaymentTypeRepo.GetByID(payment.PaymentTypeID)
		if err != nil {
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		// cancel vendotek
		deviceIP := paymentTypes.DeviceIp
		Vat := paymentTypes.Vat

		if deviceIP != "" && Vat != "" {
			// get vendoTk data by biz_id and status
			vendoTek, err := tx.BouquetRepo.GetVendoTK(bouquetID, "bouquets")
			if err != nil {
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
			vendoTekID := vendoTek.ID

			// get status in vendotek
			vendoTekStatus, err := m.getVendoTk(vendoTekID) // it's vt status by 504963. now, status is reverterd
			if err != nil {
				log.Errorf("err get vendortek %v", err)
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
			err = m.CancelVendorTk(vendoTekID, deviceIP, Vat, bouquet.TotalCost, vendoTekStatus)
			if err != nil {
				log.Errorf("err cancel vendortek %v", err)
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
		}

		refundPayment := &model.Payment{
			PaymentTypeID:           config.RefundPayment, // paymentID = 8 return payment  (Возврат)
			Amount:                  -payment.Amount,
			Comment:                 req.Comment,
			BouquetID:               payment.BouquetID,
			ClientID:                payment.ClientID,
			Client:                  payment.Client,
			CreatedByID:             payment.CreatedByID,
			StoreID:                 payment.StoreID,
			PaymentTypeBeforeRefund: &payment.PaymentTypeID,
		}

		if _, err := tx.PaymentRepo.Create(refundPayment); err != nil {
			_ = tx.Rollback()
			log.Errorf("error payment creating %v", err)
			m.jsonResponseError(writer, errors.New("error payment creating"), http.StatusInternalServerError)
			return
		}

		// get latest payment after create new payment
		LatestPayment, err := tx.PaymentRepo.GetLatestPayment()
		if err != nil {
			_ = tx.Rollback()
			log.Errorf("err create bouquet %v", err)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}
		// Get client by ID
		client, err := tx.ClientRepo.GetByID(*payment.ClientID)
		if err != nil {
			_ = tx.Rollback()
			log.Errorf("error getting client by ID: %v", err)
			m.jsonResponseError(writer, errors.New("error getting client by ID"), http.StatusInternalServerError)
			return
		}

		// create bill info
		bill := &model.BillHistory{
			ClientID:  client.ID,
			Bill:      client.Bill,
			PaymentID: LatestPayment.ID,
			CreatedAt: time.Now(),
		}

		_, err = tx.BillHistoryRepo.Create(bill)
		if err != nil {
			_ = tx.Rollback()
			log.Errorf("error creating of bill history: %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		// change client's bill when refund
		if payment.PaymentTypeID == config.ToBalance {
			// Update client's balance and other information
			client.Bill += refundPayment.Amount

			// Save the updated client information
			err = tx.ClientRepo.UpdateClientBalance(client)
			if err != nil {
				_ = tx.Rollback()
				log.Errorf("error updating client balance: %v", err)
				m.jsonResponseError(writer, errors.New("error updating client balance"), http.StatusInternalServerError)
				return
			}
		}

		if err := tx.Commit(); err != nil {
			log.Errorf("error revert bouquet %v", err)
			m.jsonResponseError(writer, errors.New("err revert bouquet"), http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, bouquet)
	}
}

func (m *Manager) revertBouquet(bouquet *model.Bouquet, tx *repository.TxFactory) error {
	bouquet.IsActive = false

	goods := make([]*model.Good, 0, len(bouquet.BouquetGoods))
	for _, bouquetGood := range bouquet.BouquetGoods {
		good, err := tx.GoodRepo.GetByID(bouquetGood.GoodID)
		if err != nil {
			return fmt.Errorf("error bouquet get bouquet %w", err)
		}
		good.Stock += float32(bouquetGood.Count)
		goods = append(goods, good)
	}

	if len(goods) > 0 {
		if err := tx.GoodRepo.UpdateGoods(goods); err != nil {
			return fmt.Errorf("error update goods %w", err)
		}
	}

	for _, bouquetPayment := range bouquet.Payments {
		if bouquetPayment.PaymentType != nil {
			if bouquetPayment.PaymentType.Code == "balance" {
				bouquet.Client.Bill += bouquetPayment.Amount
				if err := tx.ClientRepo.Update(bouquet.Client); err != nil {
					return fmt.Errorf("error update client bill %w", err)
				}
			}
		}
	}

	if err := tx.BouquetRepo.Update(bouquet); err != nil {
		return fmt.Errorf("error update bouquet %w", err)
	}

	return nil
}

type BouquetMultiRevert struct {
	BouquetIDs []int  `json:"bouquet_ids"`
	Comment    string `json:"comment"`
}

func (m *Manager) BouquetMultiRevert() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		var req BouquetMultiRevert

		decoder := json.NewDecoder(request.Body)
		if err := decoder.Decode(&req); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}

		var revertedBouquets []*model.Bouquet

		for _, bouquetID := range req.BouquetIDs {
			tx := m.factory.Tx()
			bouquet, err := tx.BouquetRepo.GetByID(bouquetID)
			if err != nil {
				log.Errorf("error getting bouquet by ID %d: %v", bouquetID, err)
				m.jsonResponseError(writer, fmt.Errorf("error getting bouquet by ID %d", bouquetID), http.StatusInternalServerError)
				return
			}

			if !bouquet.IsActive {
				m.jsonResponseError(writer, fmt.Errorf("bouquet %d already refunded", bouquetID), http.StatusInternalServerError)
				return
			}

			bouquet.UpdatedAt = time.Now()

			if err := m.revertBouquet(bouquet, tx); err != nil {
				if errR := tx.Rollback(); errR != nil {
					log.Errorf("error reverting bouquet, rollback tx %v", errR)
				}
				log.Errorf("error reverting bouquet %d: %v", bouquetID, err)
				m.jsonResponseError(writer, fmt.Errorf("error reverting bouquet %d", bouquetID), http.StatusInternalServerError)
				return
			}
			if err := tx.Commit(); err != nil {
				log.Errorf("error revert bouquet %v", err)
				m.jsonResponseError(writer, errors.New("err revert bouquet"), http.StatusInternalServerError)
				return
			}
			// Get payment data by bouquetID
			payment, err := m.paymentRepo.GetByID(bouquetID)
			if err != nil {
				log.Errorf("error getting payment for bouquet %d: %v", bouquetID, err)
				m.jsonResponseError(writer, fmt.Errorf("error getting payment for bouquet %d", bouquetID), http.StatusInternalServerError)
				return
			}

			// Update is-refund flag to payment_id
			if err := m.paymentRepo.UpdateIsRefund(payment.ID); err != nil {
				log.Errorf("error updating is_refund flag: %v", err)
				m.jsonResponseError(writer, errors.New("error updating is_refund flag"), http.StatusInternalServerError)
				return
			}

			refundPayment := &model.Payment{
				PaymentTypeID:           config.RefundPayment, // paymentID = 8 return payment (Возврат)
				Amount:                  -payment.Amount,
				Comment:                 req.Comment,
				BouquetID:               payment.BouquetID,
				ClientID:                payment.ClientID,
				Client:                  payment.Client,
				CreatedByID:             payment.CreatedByID,
				StoreID:                 payment.StoreID,
				PaymentTypeBeforeRefund: &payment.PaymentTypeID,
			}

			if _, err := m.paymentRepo.Create(refundPayment); err != nil {
				log.Errorf("error creating refund payment for bouquet %d: %v", bouquetID, err)
				m.jsonResponseError(writer, fmt.Errorf("error creating refund payment for bouquet %d", bouquetID), http.StatusInternalServerError)
				return
			}

			// Get latest payment after creating new payment
			LatestPayment, err := m.paymentRepo.GetLatestPayment()
			if err != nil {
				log.Errorf("error getting latest payment after creating refund for bouquet %d: %v", bouquetID, err)
				m.jsonResponseError(writer, fmt.Errorf("internal error"), http.StatusInternalServerError)
				return
			}

			// Get client by ID
			client, err := m.clientRepo.GetByID(*payment.ClientID)
			if err != nil {
				log.Errorf("error getting client by ID for bouquet %d: %v", bouquetID, err)
				m.jsonResponseError(writer, fmt.Errorf("error getting client by ID"), http.StatusInternalServerError)
				return
			}

			// Create bill info
			bill := &model.BillHistory{
				ClientID:  client.ID,
				Bill:      client.Bill,
				PaymentID: LatestPayment.ID,
				CreatedAt: time.Now(),
			}

			_, err = m.billHistoryRepo.Create(bill)
			if err != nil {
				log.Errorf("error creating bill history for bouquet %d: %v", bouquetID, err)
				m.jsonResponseError(writer, fmt.Errorf("error creating bill history"), http.StatusInternalServerError)
				return
			}

			// Change client's bill when refund
			if payment.PaymentTypeID == config.ToBalance {
				// Update client's balance and other information
				client.Bill += refundPayment.Amount

				// Save the updated client information
				err = m.clientRepo.UpdateClientBalance(client)
				if err != nil {
					log.Errorf("error updating client balance for bouquet %d: %v", bouquetID, err)
					m.jsonResponseError(writer, fmt.Errorf("error updating client balance"), http.StatusInternalServerError)
					return
				}
			}

			// Add the reverted bouquet to the list
			revertedBouquets = append(revertedBouquets, bouquet)
		}
		m.jsonResponse(writer, http.StatusOK, revertedBouquets)
	}
}
