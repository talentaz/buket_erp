package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

type PaymentTypeUpdateReq struct {
	Name           *string `json:"name"`
	Code           *string `json:"code"`
	System         *bool   `json:"system"`
	PaymentOption  *int    `json:"payment_option"`
	DeviceIp       *string `json:"device_ip"`
	Vat            *string `json:"vat"`
	BankSuccessUrl *string `json:"bank_success_url"`
	BankFailUrl    *string `json:"bank_fail_url"`
	BankToken      *string `json:"bank_token"`
	ClientID       *int    `json:"client_id"`
	IsClose        *bool   `json:"is_close"`
}

// PaymentTypesUpdate
// @Tags payment-types
// @Description payment-type update
// @Param id path int true "id"
// @Param message body PaymentTypeUpdateReq true "Update payment-type req"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.PaymentType
// @Router /payment-types/{id} [post]
// @Security     ApiKeyAuth
func (m *Manager) PaymentTypesUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		paymentTypeID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		req := &PaymentTypeUpdateReq{}
		if errDecode := json.NewDecoder(request.Body).Decode(req); errDecode != nil {
			m.jsonResponseError(writer, errors.New("err update payment-type"), http.StatusInternalServerError)
			return
		}

		paymentType, err := m.paymentTypeRepo.GetByID(paymentTypeID)
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("error get paymentType"), http.StatusInternalServerError)
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}

		fillUpdatePaymentTypeReq(req, paymentType)

		if err := m.paymentTypeRepo.Update(paymentType); err != nil {
			log.Errorf("err upd payment type %v", err)
			m.jsonResponseError(writer, errors.New("error update user"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, paymentType)
	}
}

func fillUpdatePaymentTypeReq(req *PaymentTypeUpdateReq, paymentType *model.PaymentType) {
	if req.Name != nil {
		paymentType.Name = *req.Name
	}
	if req.Code != nil {
		paymentType.Code = *req.Code
	}
	if req.System != nil {
		paymentType.System = *req.System
	}
	if req.PaymentOption != nil {
		paymentType.PaymentOption = *req.PaymentOption
	}
	if req.DeviceIp != nil {
		paymentType.DeviceIp = *req.DeviceIp
	}
	if req.Vat != nil {
		paymentType.Vat = *req.Vat
	}
	if req.BankSuccessUrl != nil {
		paymentType.BankSuccessUrl = *req.BankSuccessUrl
	}
	if req.BankFailUrl != nil {
		paymentType.BankFailUrl = *req.BankFailUrl
	}
	if req.BankToken != nil {
		paymentType.BankToken = *req.BankToken
	}
	if req.ClientID != nil {
		paymentType.ClientID = *&req.ClientID
	}
	if req.IsClose != nil {
		paymentType.IsClose = *req.IsClose
	}
}
