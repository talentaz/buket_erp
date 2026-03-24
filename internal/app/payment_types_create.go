package app

import (
	"encoding/json"
	"errors"
	"net/http"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
)

type PaymentTypeCreateReq struct {
	Name           string `json:"name"`
	Code           string `json:"code"`
	System         bool   `json:"system"`
	PaymentOption  int    `json:"payment_option"`
	DeviceIp       string `json:"device_ip"`
	Vat            string `json:"vat"`
	BankSuccessUrl string `json:"bank_success_url"`
	BankFailUrl    string `json:"bank_fail_url"`
	BankToken      string `json:"bank_token"`
	ClientID       int    `json:"client_id"`
	IsClose        bool   `json:"is_close"`
}

type PaymentTypeSortReq struct {
	ID   int `json:"id"`
	Sort int `json:"sort"`
}

// PaymentTypesCreate
// @Tags payment-types
// @Description payment-types create
// @Param message body PaymentTypeCreateReq true "Create payment-type req"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.PaymentType
// @Router /payment-types [post]
// @Security     ApiKeyAuth
func (m *Manager) PaymentTypesCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &PaymentTypeCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("error create payment-type"), http.StatusInternalServerError)
			return
		}
		if err := validatePaymentTypeCreateReq(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		paymentType := &model.PaymentType{
			Name:           req.Name,
			Code:           req.Code,
			System:         req.System,
			PaymentOption:  req.PaymentOption,
			DeviceIp:       req.DeviceIp,
			Vat:            req.Vat,
			BankSuccessUrl: req.BankSuccessUrl,
			BankFailUrl:    req.BankFailUrl,
			BankToken:      req.BankToken,
			ClientID:       &req.ClientID,
			IsClose:        req.IsClose,
		}

		if _, err := m.paymentTypeRepo.Create(paymentType); err != nil {
			log.Errorf("error create payment type %v", err)
			m.jsonResponseError(writer, errors.New("error create payment-type"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, paymentType)
	}
}

func validatePaymentTypeCreateReq(req *PaymentTypeCreateReq) error {
	return validation.ValidateStruct(req,
		validation.Field(&req.Name, validation.Required),
		validation.Field(&req.System, validation.Required),
		validation.Field(&req.Code, validation.Required),
	)
}

func (m *Manager) PaymentTypesSortUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		var req []PaymentTypeSortReq

		// Decode the request body into a slice of PaymentTypeSortReq
		if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
			m.jsonResponseError(writer, errors.New("invalid request payload"), http.StatusBadRequest)
			return
		}

		// Validate the request payload
		if len(req) == 0 {
			m.jsonResponseError(writer, errors.New("empty request payload"), http.StatusBadRequest)
			return
		}

		// Convert the slice of PaymentTypeSortReq to a slice of PaymentTypeSort
		var paymentTypeSorts []model.PaymentTypeSort
		for _, r := range req {
			paymentTypeSorts = append(paymentTypeSorts, model.PaymentTypeSort{
				ID:   r.ID,
				Sort: r.Sort,
			})
		}

		// Call the repository to update the sort order in the database
		if err := m.paymentTypeRepo.UpdateSortBatch(paymentTypeSorts); err != nil {
			log.Errorf("error updating payment type sort order: %v", err)
			m.jsonResponseError(writer, errors.New("error updating payment type sort order"), http.StatusInternalServerError)
			return
		}

		// Respond with success
		m.jsonResponse(writer, http.StatusOK, map[string]string{"message": "Payment types sort order updated successfully"})
	}
}
