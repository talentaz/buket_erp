package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
	"gorm.io/gorm"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
)

type ClientCreateReq struct {
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Address      string `json:"address"`
	Floor        string `json:"floor"`
	FlatNumber   string `json:"flat_number"`
	Entrance     string `json:"entrance"`
	BirthDay     string `json:"birth_day" example:"2006-01-02"`
	Active       bool   `json:"active"`
	Sale         int    `json:"sale"`
	Limit        int    `json:"limit"`
	ClientTypeID int    `json:"client_type_id"`
	Bill         int    `json:"bill"`
	Comment      string `json:"comment"`
}

// ClientCreate
// @Tags clients
// @Description client create
// @Param message body ClientCreateReq true "Create client req"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.Client
// @Router /clients [post]
// @Security     ApiKeyAuth
func (m *Manager) ClientCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		clientCreateReq := &ClientCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(clientCreateReq); err != nil {
			m.jsonResponseError(writer, errors.New("err create client"), http.StatusBadRequest)
			return
		}

		if err := validateClientCreateRequest(clientCreateReq); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		var birthDay time.Time
		birthDay, _ = time.Parse(layoutISO, clientCreateReq.BirthDay)

		client, err := m.clientRepo.Create(&model.Client{
			Name:         clientCreateReq.Name,
			Phone:        clientCreateReq.Phone,
			Address:      clientCreateReq.Address,
			Floor:        clientCreateReq.Floor,
			FlatNumber:   clientCreateReq.FlatNumber,
			Entrance:     clientCreateReq.Entrance,
			BirthDay:     birthDay,
			Active:       clientCreateReq.Active,
			Sale:         clientCreateReq.Sale,
			Limit:        clientCreateReq.Limit,
			ClientTypeID: clientCreateReq.ClientTypeID,
			Bill:         clientCreateReq.Bill,
			Comment:      clientCreateReq.Comment,
		})
		if err != nil {
			m.jsonResponseError(writer, errors.New("err create client"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, client)
	}
}

func validateClientCreateRequest(req *ClientCreateReq) error {
	return validation.ValidateStruct(req,
		validation.Field(&req.BirthDay, validation.Date(layoutISO)),
		validation.Field(&req.Name, validation.Required),
		validation.Field(&req.Limit, validation.Max(0)),
		// validation.Field(&req.ClientTypeID, validation.Required, validation.In(
		// // string(model.IndividualClientType),
		// // string(model.LegalClientType),
		// // string(model.OurClientType),
		// // string(model.CounterPartyClientType),
		// )),
	)
}

// ClientList
// @Tags clients
// @Description client list
// @Produce  json
// @Param page path int true "page number"
// @Param page_limit path int true "page items limit"
// @Param client_type path int false "filter by client type: individual,legal,counter_party,our"
// @Param name_or_phone path string false "filter by client phone or name"
// @Success 200 {object} []model.Client
// @Router /clients [get]
func (m *Manager) ClientList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		page, _ := strconv.Atoi(request.URL.Query().Get("page"))
		pageLimit, _ := strconv.Atoi(request.URL.Query().Get("page_limit"))
		ClientTypeID, _ := strconv.Atoi(request.URL.Query().Get("client_type_id"))

		filter := &repository.ClientListFilter{
			Page:  1,
			Limit: 50,
		}

		if page > 1 {
			filter.Page = page
		}

		if pageLimit >= 1 {
			filter.Limit = pageLimit
		}

		if ClientTypeID != 0 {
			filter.ClientTypeID = ClientTypeID
		}

		if request.URL.Query().Get("name_or_phone") != "" {
			filter.PhoneOrName = request.URL.Query().Get("name_or_phone")
		}

		if request.URL.Query().Get("user_role") != "" {
			filter.UserRole = request.URL.Query().Get("user_role")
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

		clients, err := m.clientRepo.List(filter, orderBy)
		if err != nil {
			log.Errorf("err get list client %v", err)
			m.jsonResponseError(writer, errors.New("err get list client"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, clients)
	}
}

// ClientGet
// @Tags clients
// @Description client get
// @Produce  json
// @Param id path int true "client id"
// @Success 200 {object} model.Client
// @Router /clients/{id} [get]
func (m *Manager) ClientGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		clientID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		client, err := m.clientRepo.GetByID(clientID)
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("error get client"), http.StatusInternalServerError)
			return
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}

		m.jsonResponse(writer, http.StatusOK, client)
	}
}

// ClientDelete
// @Tags clients
// @Description client delete
// @Produce  json
// @Param id path int true "client id"
// @Success 200
// @Router /clients/{id} [delete]
func (m *Manager) ClientDelete() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		clientID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		client, err := m.clientRepo.GetByID(clientID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
				return
			}
			m.jsonResponseError(writer, errors.New("error delete client"), http.StatusInternalServerError)
			return
		}

		if err := m.clientRepo.Delete(client); err != nil {
			m.jsonResponseError(writer, errors.New("error delete client"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, "")
	}
}

type ClientUpdateRequest struct {
	Name         *string `json:"name"`
	Phone        *string `json:"phone"`
	Address      *string `json:"address"`
	Floor        *string `json:"floor"`
	FlatNumber   *string `json:"flat_number"`
	Entrance     *string `json:"entrance"`
	BirthDay     *string `json:"birth_day" example:"2006-01-02"`
	Active       *bool   `json:"active"`
	Sale         *int    `json:"sale"`
	Limit        *int    `json:"limit"`
	ClientTypeID *int    `json:"client_type_id"`
	Bill         *int    `json:"bill"`
	Comment      *string `json:"comment"`
}

// ClientUpdate
// @Tags clients
// @Description client update
// @Produce  json
// @Param message body ClientUpdateRequest true "update client req"
// @Param id path int true "client id"
// @Success 200 {object} model.Client
// @Router /clients/{id} [post]
func (m *Manager) ClientUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		clientID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		oldClient, err := m.clientRepo.GetByID(clientID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}
		if err != nil {
			log.Errorf("err update client %v", err)
			m.jsonResponseError(writer, errors.New("err update client"), http.StatusInternalServerError)
			return
		}

		client, err := m.clientRepo.GetByID(clientID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}
		if err != nil {
			log.Errorf("err update client %v", err)
			m.jsonResponseError(writer, errors.New("err update client"), http.StatusInternalServerError)
			return
		}

		req := &ClientUpdateRequest{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, errors.New("err update client"), http.StatusBadRequest)
			return
		}

		// if err := validateClientUpdateRequest(req); err != nil {
		// 	m.jsonResponseError(writer, err, http.StatusBadRequest)
		// 	return
		// }

		fillUpdateClientRequest(req, client)

		// add validation for Name, client's type, Phone Number
		if client.Name == "" {
			m.jsonResponseError(writer, errors.New("empty client's name"), http.StatusInternalServerError)
			return
		}
		if client.ClientTypeID == 0 {
			m.jsonResponseError(writer, errors.New("empty client's type"), http.StatusInternalServerError)
			return
		}
		if client.Phone == "" {
			m.jsonResponseError(writer, errors.New("empty client's phone number"), http.StatusInternalServerError)
			return
		}

		if err := m.clientRepo.Update(client); err != nil {
			log.Errorf("err update client %v", err)
			m.jsonResponseError(writer, errors.New("err update client"), http.StatusInternalServerError)
			return
		}

		// Cascade update to orders table - update client info where client_id matches
		if err := m.orderRepo.UpdateClientInfoInOrders(clientID, client.Name, client.Phone); err != nil {
			log.Errorf("err updating client info in orders %v", err)
			m.jsonResponseError(writer, errors.New("err updating client info in orders"), http.StatusInternalServerError)
			return
		}

		// Cascade update to orders table - update recipient info where recipient_id matches
		if err := m.orderRepo.UpdateRecipientInfoInOrders(clientID, client.Name, client.Phone); err != nil {
			log.Errorf("err updating recipient info in orders %v", err)
			m.jsonResponseError(writer, errors.New("err updating recipient info in orders"), http.StatusInternalServerError)
			return
		}

		newClient, err := m.clientRepo.GetByID(clientID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, err, http.StatusNotFound)
				return
			}
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		err = m.ClientHistory(oldClient, newClient, currentUser.ID)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
		}

		m.jsonResponse(writer, http.StatusOK, newClient)
	}
}

func fillUpdateClientRequest(req *ClientUpdateRequest, client *model.Client) {
	if req.Name != nil {
		client.Name = *req.Name
	}

	if req.Phone != nil {
		client.Phone = *req.Phone
	}

	if req.Address != nil {
		client.Address = *req.Address
	}
	if req.Floor != nil {
		client.Floor = *req.Floor
	}
	if req.FlatNumber != nil {
		client.FlatNumber = *req.FlatNumber
	}
	if req.Entrance != nil {
		client.Entrance = *req.Entrance
	}
	if req.BirthDay != nil {
		var birthDay time.Time
		birthDay, _ = time.Parse(layoutISO, *req.BirthDay)
		client.BirthDay = birthDay
	}
	if req.Active != nil {
		client.Active = *req.Active
	}
	if req.Sale != nil {
		client.Sale = *req.Sale
	}
	if req.Limit != nil {
		client.Limit = *req.Limit
	}
	if req.ClientTypeID != nil {
		client.ClientTypeID = *req.ClientTypeID
	}
	if req.Bill != nil {
		client.Bill = *req.Bill
	}
	if req.Comment != nil {
		client.Comment = *req.Comment
	}
}

func (m *Manager) ClientType() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		orderDeliveryType, err := m.clientRepo.ClientTypeList()
		if err != nil {
			log.Errorf("err get order delivery type list %v", err)
			m.jsonResponseError(writer, errors.New("err get order delivery type list"), http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, orderDeliveryType)
	}
}

func (m *Manager) UpdateClientByID() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		clientID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		client, err := m.clientRepo.GetByID(clientID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, err, http.StatusNotFound)
				return
			}
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		// Split the Name field by the hyphen delimiter
		nameSplite := strings.Split(client.Name, "-")
		namePrefix := nameSplite[0]
		phoneSplite := strings.Split(client.Phone, "-")
		phonePrefix := phoneSplite[0]

		// update client name and phone by date
		client.Name = namePrefix + "-" + strconv.FormatInt(time.Now().Unix(), 10)
		client.Phone = phonePrefix + "-" + strconv.FormatInt(time.Now().Unix(), 10)
		client.IsDeleted = true

		if err := m.clientRepo.Update(client); err != nil {
			log.Errorf("err update client %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, client)
	}
}

func (m *Manager) ClientHistory(oldClient *model.Client, newClient *model.Client, updatedID int) error {
	changeHistory := model.ChangeHistory{
		ChangeContents: "",
		BizID:          newClient.ID,
		Type:           "clients",
		UpdatedBy:      updatedID,
		UpdatedAt:      time.Now(),
	}
	if oldClient.Name != newClient.Name {
		changeHistory.ChangeContents += fmt.Sprintf("Name (%v to %v), ", oldClient.Name, newClient.Name)
	}
	if oldClient.Phone != newClient.Phone {
		changeHistory.ChangeContents += fmt.Sprintf("Phone (%v to %v), ", oldClient.Name, newClient.Name)
	}
	if oldClient.Address != newClient.Address {
		changeHistory.ChangeContents += fmt.Sprintf("Address (%v to %v), ", oldClient.Address, newClient.Address)
	}
	if oldClient.Floor != newClient.Floor {
		changeHistory.ChangeContents += fmt.Sprintf("Floor (%v to %v), ", oldClient.Floor, newClient.Floor)
	}
	if oldClient.FlatNumber != newClient.FlatNumber {
		changeHistory.ChangeContents += fmt.Sprintf("FlatNumber (%v to %v), ", oldClient.FlatNumber, newClient.FlatNumber)
	}
	if oldClient.Entrance != newClient.Entrance {
		changeHistory.ChangeContents += fmt.Sprintf("Entrance (%v to %v), ", oldClient.Entrance, newClient.Entrance)
	}
	if oldClient.BirthDay != newClient.BirthDay {
		changeHistory.ChangeContents += fmt.Sprintf("BirthDay (%v to %v), ", oldClient.BirthDay, newClient.BirthDay)
	}
	if oldClient.Active != newClient.Active {
		changeHistory.ChangeContents += fmt.Sprintf("Active (%v to %v), ", oldClient.Active, newClient.Active)
	}
	if oldClient.Sale != newClient.Sale {
		changeHistory.ChangeContents += fmt.Sprintf("Sale (%v to %v), ", oldClient.Sale, newClient.Sale)
	}
	if oldClient.Limit != newClient.Limit {
		changeHistory.ChangeContents += fmt.Sprintf("Limit (%v to %v), ", oldClient.Limit, newClient.Limit)
	}
	if oldClient.ClientTypeID != newClient.ClientTypeID {
		changeHistory.ChangeContents += fmt.Sprintf("ClientTypeID (%v to %v), ", oldClient.ClientTypeID, newClient.ClientTypeID)
	}
	if oldClient.Bill != newClient.Bill {
		changeHistory.ChangeContents += fmt.Sprintf("Bill (%v to %v), ", oldClient.Bill, newClient.Bill)
	}
	if oldClient.Comment != newClient.Comment {
		changeHistory.ChangeContents += fmt.Sprintf("Comment (%v to %v), ", oldClient.Comment, newClient.Comment)
	}
	if changeHistory.ChangeContents != "" {
		err := m.historyRepo.CreateChangeHistory(&changeHistory)
		if err != nil {
			return err // Return the error
		}
	}
	return nil
}
