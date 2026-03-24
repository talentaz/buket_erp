package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/julienschmidt/httprouter"
	"github.com/lib/pq"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
	"gorm.io/gorm"
)

type OrderCreateReq struct {
	OrderSourceIDs pq.Int64Array `gorm:"type:int64[]" json:"order_source_ids"`
	DeliveryTypeID int           `json:"delivery_type_id"`
	// OrderStatus     string `json:"order_status" enums:"completed,accepted,additionalOrder,delivered,deliveredForDelivery,canceled,ended"`
	OrderStatusID int     `json:"order_status_id"`
	PaymentTypeID *int    `json:"payment_type_id"`
	Cost          *string `json:"cost"`
	PrePayment    int     `json:"pre_payment"`
	AlreadyPaid   bool    `json:"already_paid"`
	TimesOfDay    string  `json:"times_of_day" enums:"morning,noon,evening"`
	Comment       string  `json:"comment"`
	// client
	ClientID     *int   `json:"client_id"`
	ClientName   string `json:"client_name"`
	ClientPhone  string `json:"client_phone"`
	ClientTypeID int    `json:"client_type_id"`
	// Delivery
	Date              string                      `json:"date" example:"2006-01-02"`
	DeliveryTime      string                      `json:"delivery_time"`
	Incognito         bool                        `json:"incognito"`
	IsRecipientClient bool                        `json:"is_recipient_client"`
	RecipientID       *int                        `json:"recipient_id"`
	RecipientName     string                      `json:"recipient_name"`
	DeliveryCost      int                         `json:"delivery_cost"`
	Bouquets          []*IncomingBouquetWithGoods `json:"bouquets"`

	Coordinates      string `json:"coordinates"`
	AddresseeName    string `json:"addressee_name"`
	AddresseePhone   string `json:"addressee_phone"`
	Address          string `json:"address"`
	Entrance         string `json:"entrance"`
	Flat             string `json:"flat"`
	Floor            string `json:"floor"`
	CourierID        *int   `json:"courier_id"`
	IsPhoto          bool   `json:"is_photo"`
	IsPhoneCall      bool   `json:"is_phone_call"`
	TotalCostComment string `json:"total_cost_comment"`
	IsReserved       bool   `json:"is_reserved"`
	StoreID          int    `json:"store_id"`
}

type IncomingBouquet struct {
	GoodID         *int   `json:"good_id"`
	Name           string `json:"name"`
	Count          int    `json:"count"`
	Place          string `json:"place"`
	Source         string `json:"source"`
	Done           bool   `json:"done"`
	IsBackCharge   bool   `json:"is_back_charge"`
	ReservedStatus bool   `json:"reserved_status"`
	Blanks         int    `json:"blanks"`
}

type IncomingBouquetWithGoods struct {
	Name         string             `json:"name"`
	Count        int                `json:"count"`
	Place        string             `json:"place"`
	BouquetGoods []*IncomingBouquet `json:"bouquet_goods"`
	Done         bool               `json:"done"`
}

type OrderBouquet struct {
	Name           string `json:"name"`
	Count          int    `json:"count"`
	Place          string `json:"place"`
	Done           bool   `json:"done"`
	ReservedStatus bool   `json:"reserved_status"`
	Blank          int    `json:"blank"`
}

type OrderGoods struct {
	ID              int    `json:"id"`
	GoodID          *int   `json:"good_id"`
	SyncedBouquetID *int   `json:"synced_bouquet_id"`
	Count           int    `json:"count"`
	Place           string `json:"place"`
	Done            bool   `json:"done"`
	IsBackCharge    bool   `json:"is_back_charge"`
	ReservedStatus  bool   `json:"reserved_status"`
	Blank           int    `json:"blank"`
}

// OrderCreate
// @Tags orders
// @Description order create
// @Param message body OrderCreateReq true "Create order req"
// @Accept  json
// @Produce  json
// @Success 200 {object} adapter.Order
// @Router /orders [post]
// @Security     ApiKeyAuth
//
//nolint:funlen
func (m *Manager) OrderCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()

		req := &OrderCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, errors.New("err create order"), http.StatusBadRequest)
			return
		}

		if err := validateOrderCreateRequest(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		if req.ClientID == nil {

			// check existing client by phone number
			var REGPhone sql.NullString
			// REGPhone = ExtractPhoneNumber("+7 (999) 999-99-99")
			REGPhone = ExtractPhoneNumber(req.ClientPhone)
			ClientExist, err := m.clientRepo.ExistByPhoneNumber(REGPhone, req.ClientPhone) //check existing client
			if err != nil {
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}

			if ClientExist.ID == 0 {
				if err != nil {
					log.Fatal(err)
				}
				// save address
				if req.IsRecipientClient {
					client, err := tx.ClientRepo.Create(&model.Client{
						Name:         req.ClientName,
						Phone:        req.ClientPhone,
						Address:      req.Address,
						Floor:        req.Floor,
						FlatNumber:   req.Flat,
						Entrance:     req.Entrance,
						Active:       true,
						ClientTypeID: req.ClientTypeID,
						CreatedAt:    time.Now(),
					})
					req.ClientID = &client.ID
					if err != nil {
						log.Errorf("err order - create client %v", err)
						_ = tx.Rollback()
						m.jsonResponseError(writer, errors.New("err create client"), http.StatusInternalServerError)
						return
					}
				} else {
					client, err := tx.ClientRepo.Create(&model.Client{
						Name:         req.ClientName,
						Phone:        req.ClientPhone,
						Address:      req.Address,
						Floor:        req.Floor,
						FlatNumber:   req.Flat,
						Entrance:     req.Entrance,
						Active:       true,
						ClientTypeID: req.ClientTypeID,
						CreatedAt:    time.Now(),
					})
					req.ClientID = &client.ID
					if err != nil {
						log.Errorf("err order - create client %v", err)
						_ = tx.Rollback()
						m.jsonResponseError(writer, errors.New("err create client"), http.StatusInternalServerError)
						return
					}
				}

			} else {
				req.ClientID = &ClientExist.ID
			}
		}

		deliveryType := req.DeliveryTypeID
		if deliveryType == 2 { // if type is delivery
			if req.RecipientID == nil {
				// check existing client by phone number
				var REGPhone sql.NullString
				// REGPhone = ExtractPhoneNumber("+7 (999) 999-99-99")
				REGPhone = ExtractPhoneNumber(req.AddresseePhone)
				ClientExist, err := m.clientRepo.ExistByPhoneNumber(REGPhone, req.AddresseePhone) //check existing client
				if err != nil {
					m.jsonResponseError(writer, err, http.StatusInternalServerError)
					return
				}

				if ClientExist.ID == 0 {
					if err != nil {
						log.Fatal(err)
					}
					// isrecipeint logic
					if req.IsRecipientClient {
						req.RecipientID = req.ClientID
					} else {
						recipientClient := &model.Client{
							Name:         req.RecipientName,
							Phone:        req.AddresseePhone,
							Address:      req.Address,
							Floor:        req.Floor,
							FlatNumber:   req.Flat,
							Entrance:     req.Entrance,
							Active:       true,
							ClientTypeID: 1, // individual type
							CreatedAt:    time.Now(),
						}

						recipeint, err := tx.ClientRepo.Create(recipientClient)
						if err != nil {
							log.Errorf("err order - create recipient client %v", err)
							_ = tx.Rollback()
							m.jsonResponseError(writer, errors.New("err create client"), http.StatusInternalServerError)
							return
						}
						req.RecipientID = &recipeint.ID
					}

				} else {
					req.RecipientID = &ClientExist.ID
					// errorMessage := fmt.Sprintf("Client already exists with phone number: %s", REGPhone.String)
					// m.jsonResponseError(writer, errors.New(errorMessage), http.StatusInternalServerError)
					// return
				}
			}
		}

		var date time.Time
		date, _ = time.Parse(layoutISO, req.Date)

		orderBouquets := make([]*model.OrderBouquet, 0)
		orderGoods := make([]*model.OrderGoods, 0)

		// Handle the bouquets array - prepare data but don't create yet
		if err := m.prepareBouquetsData(req.Bouquets, &orderBouquets, &orderGoods, tx, writer); err != nil {
			return
		}

		orderModel := &model.Order{
			OrderSourceIDs: req.OrderSourceIDs,
			DeliveryTypeID: req.DeliveryTypeID,
			OrderStatusID:  req.OrderStatusID,
			Cost:           req.Cost,
			PrePayment:     req.PrePayment,
			AlreadyPaid:    req.AlreadyPaid,
			ClientID:       req.ClientID,
			ClientName:     &req.ClientName,
			ClientPhone:    &req.ClientPhone,
			ClientTypeID:   &req.ClientTypeID,
			UserID:         currentUser.ID,
			PaymentTypeID:  req.PaymentTypeID,
			// Bouquets:          orderBouquets, // Remove this - bouquets will be created separately
			Comment:           req.Comment,
			CreatedAt:         time.Now(),
			Date:              date,
			CourierID:         req.CourierID,
			DeliveryTime:      req.DeliveryTime,
			TimesOfDay:        model.TimesOfDayType(req.TimesOfDay),
			Incognito:         req.Incognito,
			IsRecipientClient: req.IsRecipientClient,
			RecipientID:       req.RecipientID,
			DeliveryCost:      req.DeliveryCost,
			Coordinates:       req.Coordinates,
			Address:           req.Address,
			AddresseePhone:    req.AddresseePhone,
			AddresseeName:     req.AddresseeName,
			Entrance:          req.Entrance,
			Flat:              req.Flat,
			Floor:             req.Floor,
			IsPhoto:           req.IsPhoto,
			IsPhoneCall:       req.IsPhoneCall,
			TotalCostComment:  req.TotalCostComment,
			IsReserved:        req.IsReserved,
			StoreID:           req.StoreID,
		}

		order, errCreateOrder := tx.OrderRepo.Create(orderModel)
		if errCreateOrder != nil {
			log.Errorf("err create order %v", errCreateOrder)
			_ = tx.Rollback()
			m.jsonResponseError(writer, errors.New("err create order"), http.StatusInternalServerError)
			return
		}

		// Now create the actual bouquets and goods with proper relationships
		createdBouquets, err := m.createBouquetsAndGoods(req.Bouquets, order.ID, tx, writer)
		if err != nil {
			return
		}

		// add user to change history
		// changeHistory := model.ChangeHistory{
		// 	ChangeContents: "Created New order by " + currentUser.Name,
		// 	BizID:          order.ID,
		// 	Type:           "orders",
		// 	UpdatedBy:      currentUser.ID,
		// 	UpdatedAt:      time.Now(),
		// }

		// err := tx.HistoryRepo.CreateChangeHistory(&changeHistory)
		// if err != nil {
		// 	log.Errorf("err create order %v", err)
		// 	_ = tx.Rollback()
		// 	m.jsonResponseError(writer, errors.New("created change history"), http.StatusInternalServerError)
		// 	return
		// }

		if err := m.CreateChangeHistory(order, currentUser.ID, currentUser.Name); err != nil {
			m.jsonResponseError(writer, errors.New("error creating history"), http.StatusInternalServerError)
		}

		bitClient := &Client{
			Name:  sql.NullString{String: req.ClientName, Valid: true},
			Phone: sql.NullString{String: req.ClientPhone, Valid: true},
		}

		bitRecipient := &Recipient{
			AddresseeName:  sql.NullString{String: req.AddresseeName, Valid: true},
			AddresseePhone: sql.NullString{String: req.AddresseePhone, Valid: true},
			Address:        sql.NullString{String: req.Address, Valid: true},
			Entrance:       sql.NullString{String: req.Entrance, Valid: true},
			Flat:           sql.NullString{String: req.Flat, Valid: true},
			Floor:          sql.NullString{String: req.Floor, Valid: true},
			Date:           sql.NullString{String: req.Date, Valid: true},
			Time:           sql.NullString{String: req.DeliveryTime, Valid: true},
		}

		BitPrice, err := extractNumber(*req.Cost)
		if err != nil {
			log.Fatalf("Error: %v", err)
		}
		bitOrder := &B24Order{
			Paid:          config.B24_PAID_N,
			AllowDelivery: config.B24_DELIVERY_N,
			PriceDelivery: float32(req.DeliveryCost),
			Price:         BitPrice,
			SumPaid:       float32(req.DeliveryCost) + float32(BitPrice),
			DeliveryID:    2, // pickup
			PaymentTypeID: req.PaymentTypeID,
			Comment:       req.Comment,
		}
		// convert paid status
		if req.AlreadyPaid {
			bitOrder.Paid = config.B24_PAID_Y
		}
		if req.DeliveryTypeID == 2 { // if type is delivery
			bitOrder.AllowDelivery = config.B24_DELIVERY_Y
			bitOrder.DeliveryID = 14 // delivery
		}

		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		bouquetComment := m.orderBouquetsToString(createdBouquets)
		BitOrderID, errOrder := m.createOrderB24(bitOrder, bitClient, bitRecipient, bouquetComment)
		if errOrder != nil {
			// log.Errorf("err create order to B24 %v", errCreateOrder)
			log.Errorf("err create order to B24 %v")
			m.jsonResponseError(writer, errors.New("err create order to B24"), http.StatusInternalServerError)
			return
		}
		errUpdate := m.orderRepo.UpdateOrderBit24(order.ID, BitOrderID)
		if errUpdate != nil {
			log.Errorf("err update order %v", errUpdate)
			m.jsonResponseError(writer, errors.New("err update order"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, order)
		// m.jsonResponse(writer, http.StatusCreated, "assa")
	}
}

func (m *Manager) orderBouquetsToString(orderBouquets []*model.OrderBouquet) string {
	var result []string
	for _, bouquet := range orderBouquets {
		result = append(result, fmt.Sprintf(`Name: "%s", Count: %d, Place: "%s", Done: %t`, bouquet.Name, bouquet.Count, bouquet.Place, bouquet.Done))
	}
	return strings.Join(result, "\n")
}

//nolint:dupl
func validateOrderCreateRequest(req *OrderCreateReq) error {
	return validation.ValidateStruct(req,
		validation.Field(&req.Date, validation.Date(layoutISO)),
		// validation.Field(&req.OrderSourceType, validation.Required, validation.In(
		// 	string(model.ChatOrderSourceType),
		// 	string(model.PhoneOrderSourceType),
		// 	string(model.SiteOrderSourceType),
		// 	string(model.MyselfOrderSourceType),
		// 	string(model.ViberOrderSourceType),
		// 	string(model.WhatsAppOrderSourceType),
		// )),
		// validation.Field(&req.DeliveryType, validation.Required, validation.In(
		// 	string(model.PickupDeliveryType),
		// 	string(model.DeliveryDeliveryType),
		// )),
		// validation.Field(&req.OrderStatus, validation.Required, validation.In(
		// 	string(model.CompletedOrderStatus),
		// 	string(model.AcceptedOrderStatus),
		// 	string(model.AdditionalOrderOrderStatus),
		// 	string(model.DeliveredOrderStatus),
		// 	string(model.DeliveredForDeliveryOrderStatus),
		// 	string(model.CanceledOrderStatus),
		// 	string(model.EndedOrderStatus),
		// )),
		validation.Field(&req.TimesOfDay, validation.In(
			string(model.MorningTimesOfDayType),
			string(model.NoonTimesOfDayType),
			string(model.EveningTimesOfDayType),
		)),
		// validation.Field(&req.ClientTypeID, validation.Required, validation.In(
		// // string(model.IndividualClientType),
		// // string(model.LegalClientType),
		// // string(model.OurClientType),
		// // string(model.CounterPartyClientType),
		// )),
	)
}

// insert order to b24
func (m *Manager) createOrderB24(bitOrder *B24Order, client *Client, recipient *Recipient, bouquetComment string) (int, error) {
	paySystemID := getPaySystemID(bitOrder.PaymentTypeID)
	contactID, err := m.getOrCreateContactID(client.Name.String, client.Phone.String)
	if err != nil {
		return 0, fmt.Errorf("failed to get/create contact: %v", err)
	}
	clientEmail := client.Phone.String + "@buket-ug.ru"
	dateValue := recipient.Date.String
	if parsed, err := time.Parse(layoutISO, recipient.Date.String); err == nil {
		dateValue = parsed.Format("02.01.2006")
	}
	orderFields := map[string]any{
		"lid":             "nb",
		"personTypeId":    3,
		"currency":        "RUB",
		"price":           bitOrder.SumPaid,
		"priceDelivery":   bitOrder.PriceDelivery,
		"payed":           bitOrder.Paid,
		"allowDelivery":   bitOrder.AllowDelivery,
		"deliveryId":      bitOrder.DeliveryID,
		"statusId":        config.SEND_TO_FS_F,
		"userDescription": bouquetComment,
		"userId":          contactID,
		"contactId":       contactID,
		"paySystemId":     paySystemID,
	}
	var orderResp map[string]any
	if _, err := m.bitrixCall("sale.order.add", map[string]any{"fields": orderFields}, &orderResp); err != nil {
		return 0, fmt.Errorf("failed to create order via REST: %v", err)
	}
	orderID := 0
	if v, ok := orderResp["order"]; ok {
		if om, ok := v.(map[string]any); ok {
			orderID = toInt(om["id"])
		}
	}
	if orderID == 0 {
		orderID = toInt(orderResp["id"])
	}
	if orderID == 0 {
		return 0, fmt.Errorf("failed to parse order id from REST response")
	}
	props := []map[string]any{
		{"orderPropsId": 47, "value": dateValue},
		{"orderPropsId": 56, "value": clientEmail},
		{"orderPropsId": 48, "value": client.Name.String},
		{"orderPropsId": 50, "value": client.Phone.String},
		{"orderPropsId": 52, "value": recipient.AddresseeName.String},
		{"orderPropsId": 55, "value": recipient.Address.String},
		{"orderPropsId": 59, "value": recipient.Time.String},
		{"orderPropsId": 60, "value": recipient.AddresseePhone.String},
		{"orderPropsId": 62, "value": recipient.Floor.String},
		{"orderPropsId": 44, "value": recipient.Flat.String},
		{"orderPropsId": 45, "value": recipient.Entrance.String},
	}
	_, err = m.bitrixCall("sale.propertyvalue.modify", map[string]any{
		"fields": map[string]any{
			"order": map[string]any{
				"id":             orderID,
				"propertyValues": props,
			},
		},
	}, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to set order properties via REST: %v", err)
	}
	paymentFields := map[string]any{
		"orderId":     orderID,
		"paySystemId": paySystemID,
		"sum":         bitOrder.SumPaid,
		"paid":        bitOrder.Paid,
		"comments":    bouquetComment,
	}
	if bitOrder.Paid == "Y" {
		paymentFields["datePaid"] = time.Now().Format(time.RFC3339)
	}
	if _, err := m.bitrixCall("sale.payment.add", map[string]any{"fields": paymentFields}, nil); err != nil {
		return 0, fmt.Errorf("failed to add payment via REST: %v", err)
	}
	return orderID, nil
}

func getPaymentName(db *sql.DB, id int) (string, error) {
	query := "SELECT NAME FROM b_sale_pay_system_action WHERE ID = ?"

	// Execute the query
	var paymentName string
	err := db.QueryRow(query, id).Scan(&paymentName)
	if err != nil {
		if err == sql.ErrNoRows {
			// No result found for the given ID
			return "", fmt.Errorf("no name found for payment system ID %d", id)
		}
		// Handle other potential errors
		return "", fmt.Errorf("error fetching name for payment system ID %d: %v", id, err)
	}

	return paymentName, nil
}

func generateAccountNumber(orderID int64) string {
	currentDay := time.Now().Format("02")
	return fmt.Sprintf("%d/%s/01", orderID, currentDay)
}

func getPaySystemID(paymentTypeID *int) int {
	if paymentTypeID == nil {
		return 40
	}
	switch *paymentTypeID {
	case 1:
		return 40
	case 2:
		return 40
	// Add more cases as needed
	default:
		return 40 // Default to 0 or another appropriate value
	}
}

func getClientEmail(db *sql.DB, newClientID int64) (string, error) {
	query := "SELECT EMAIL FROM b_user WHERE ID = ?"

	// Execute the query
	var clientEmail string
	err := db.QueryRow(query, newClientID).Scan(&clientEmail)
	if err != nil {
		if err == sql.ErrNoRows {
			// No result found for the given ID
			return "", fmt.Errorf("no email found for client ID %d", newClientID)
		}
		// Handle other potential errors
		return "", fmt.Errorf("error fetching email for client ID %d: %v", newClientID, err)
	}

	return clientEmail, nil
}

// check existing phone number
func (m *Manager) existingClient(phone string) (int64, error) {
	// Extract the phone number from the input
	phoneNumber := ExtractPhoneNumber(phone)
	if phoneNumber.Valid {
		phone = phoneNumber.String
	}

	db, err := m.B24Connect()
	if err != nil {
		return 0, fmt.Errorf("Failed to connect to B24 database: %v", err)
	}
	defer db.Close()

	// Define a SQL query to retrieve the first ID of a client with the given phone number
	query := "SELECT id FROM b_user WHERE REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(personal_phone, '+', ''), '-', ''), ' ', ''), '(', ''), ')', '') = ? LIMIT 1"
	// Execute the query and store the result in a variable
	var clientID int64
	err = db.QueryRow(query, phone).Scan(&clientID)
	if err != nil {
		if err == sql.ErrNoRows {
			// No client found with the given phone number
			return 0, nil
		}
		return 0, fmt.Errorf("Error executing query: %v", err)
	}

	// Return the client ID and no error
	return clientID, nil
}

func extractNumber(input string) (float64, error) {
	// Regular expression to match digits
	re := regexp.MustCompile(`\d+`)
	// Find the first match in the input string
	match := re.FindString(input)
	if match == "" {
		return 0, nil
	}
	// Convert the matched string to a float
	number, err := strconv.ParseFloat(match, 64)
	if err != nil {
		return 0, nil
	}
	return number, nil
}

func (m *Manager) CreateChangeHistory(order *model.Order, updatedID int, userName string) error {
	changeHistory := model.ChangeHistory{
		ChangeContents: "Created New order by " + userName,
		BizID:          order.ID,
		Type:           "orders",
		UpdatedBy:      updatedID,
		UpdatedAt:      time.Now(),
	}

	changeHistory.ChangeContents += fmt.Sprintf("Client: (%v), ", *order.ClientName)

	changeHistory.ChangeContents += fmt.Sprintf("Recipient: (%v), ", order.AddresseeName)

	changeHistory.ChangeContents += fmt.Sprintf("Address: (%v), ", order.Address)

	changeHistory.ChangeContents += fmt.Sprintf("Entrance: (%v), ", order.Entrance)

	// if oldOrder.OrderSource != newOrder.OrderSource {
	// 	changeHistory.ChangeContents += fmt.Sprintf("OrderSource(%v), ", oldOrder.OrderSource, newOrder.OrderSource)
	// }
	changeHistory.ChangeContents += fmt.Sprintf("DeliveryType: (%v), ", order.DeliveryTypeID)

	if order.DeliveryTypeID == 2 { //if type is delivery
		changeHistory.ChangeContents += fmt.Sprintf("Incognito: (%v), ", order.Incognito)

		changeHistory.ChangeContents += fmt.Sprintf("RecipientID: (%v), ", order.RecipientID)

		changeHistory.ChangeContents += fmt.Sprintf("Coordinates: (%v), ", order.Coordinates)

	}

	changeHistory.ChangeContents += "New bouquets were created: "
	for i := range order.Bouquets {
		changeHistory.ChangeContents += fmt.Sprintf("'%s' (Count: %d), ", order.Bouquets[i].Name, order.Bouquets[i].Count)
	}

	if &order.DeliveryTime != nil {
		changeHistory.ChangeContents += fmt.Sprintf("DeliveryTime: (%v), ", order.DeliveryTime)
	}

	if &order.TimesOfDay != nil {
		changeHistory.ChangeContents += "TimesOfDay("

		switch order.TimesOfDay {
		case model.MorningTimesOfDayType:
			changeHistory.ChangeContents += "Утро to "
		case model.NoonTimesOfDayType:
			changeHistory.ChangeContents += "День to "
		case model.EveningTimesOfDayType:
			changeHistory.ChangeContents += "Вечер to "
		default:
			changeHistory.ChangeContents += "Undefined Times of Day to "
		}
	}

	if &order.OrderStatusID != nil {
		changeHistory.ChangeContents += "Status("
		switch order.OrderStatusID {
		case 2: //complted
			changeHistory.ChangeContents += "Выполнен to "
		case 1: //accepted
			changeHistory.ChangeContents += "Принят to "
		case 7: //additional order
			changeHistory.ChangeContents += "Дозаказ to "
		case 4: //deliverd status
			changeHistory.ChangeContents += "Доставлен to "
		case 3: // deliverd for status
			changeHistory.ChangeContents += "Отдан в доставку to "
		case 5: // canceled
			changeHistory.ChangeContents += "Отменен to "
		case 6:
			changeHistory.ChangeContents += "Завершен to "
		default:
			changeHistory.ChangeContents += string(order.OrderStatusID) + " to "
		}
	}

	if &order.DeliveryComment != nil {
		changeHistory.ChangeContents += fmt.Sprintf("комментарий о доставке:(%v) ", order.DeliveryComment)
	}

	if &order.Cost != nil {
		changeHistory.ChangeContents += fmt.Sprintf("Cost: (%s), ", *order.Cost)
	}

	if &order.PrePayment != nil {
		changeHistory.ChangeContents += fmt.Sprintf("PrePayment(%v), ", order.PrePayment)
	}

	if order.PaymentTypeID != nil {
		paymentTypes, err := m.paymentTypeRepo.List()
		if err != nil {
			return err
		}

		var oldPaymentType string

		for _, paymentType := range paymentTypes {
			if paymentType.ID == *order.PaymentTypeID {
				oldPaymentType = paymentType.Name
			}
		}

		changeHistory.ChangeContents += fmt.Sprintf("PaymentType(%v), ", oldPaymentType)
	}

	if &order.AlreadyPaid != nil {
		changeHistory.ChangeContents += fmt.Sprintf("AlreadyPaid(%v), ", order.AlreadyPaid)
	}

	if &order.Comment != nil {
		changeHistory.ChangeContents += fmt.Sprintf("Comment(%v), ", order.Comment)
	}

	// Call the createChangeHistory function to save the change history record
	if changeHistory.ChangeContents != "" {
		err := m.historyRepo.CreateChangeHistory(&changeHistory)
		if err != nil {
			return err // Return the error
		}
	}

	return nil // Return nil if no errors occurred
}

// prepareBouquetsData prepares bouquet and goods data and handles inventory deduction
func (m *Manager) prepareBouquetsData(
	bouquets []*IncomingBouquetWithGoods,
	orderBouquets *[]*model.OrderBouquet,
	orderGoods *[]*model.OrderGoods,
	tx *repository.TxFactory,
	writer http.ResponseWriter,
) error {
	for _, bouquet := range bouquets {
		// Create the main bouquet
		*orderBouquets = append(*orderBouquets, &model.OrderBouquet{
			Name:  bouquet.Name,
			Count: bouquet.Count,
			Place: bouquet.Place,
		})

		// Process the bouquet_goods array
		for _, b := range bouquet.BouquetGoods {
			// Debug logging
			log.Debugf("Processing bouquet good: %+v", b)
			log.Debugf("GoodID pointer: %p", b.GoodID)
			if b.GoodID != nil {
				log.Debugf("GoodID value: %d", *b.GoodID)
			}

			// Only process if GoodID has a valid value
			if m.isValidGoodID(b.GoodID) {
				if b.Source == "goods" {
					if err := m.processIndividualGood(b, orderGoods, tx, writer); err != nil {
						return err
					}
				} else if b.Source == "bouquets" {
					if err := m.processBouquetItem(b, orderGoods, tx, writer); err != nil {
						return err
					}
				} else {
					// Handle unknown source or empty source
					log.Errorf("unknown or empty source type: %s", b.Source)
					_ = tx.Rollback()
					m.jsonResponseError(writer, errors.New("unknown source type"), http.StatusBadRequest)
					return errors.New("unknown source type")
				}
			}
		}
	}
	return nil
}

// processIndividualGood handles processing of individual goods
func (m *Manager) processIndividualGood(
	b *IncomingBouquet,
	orderGoods *[]*model.OrderGoods,
	tx *repository.TxFactory,
	writer http.ResponseWriter,
) error {
	// Handle individual goods
	*orderGoods = append(*orderGoods, &model.OrderGoods{
		GoodID:          b.GoodID,
		SyncedBouquetID: nil,
		Count:           b.Count,
		Place:           b.Place,
		ReservedStatus:  b.ReservedStatus,
		Blank:           b.Blanks,
	})

	// Validate GoodID is not nil
	if b.GoodID == nil {
		log.Errorf("GoodID is nil for goods source")
		_ = tx.Rollback()
		m.jsonResponseError(writer, errors.New("good_id is required for goods source"), http.StatusBadRequest)
		return errors.New("good_id is required for goods source")
	}

	// discount goods count
	good, err := m.goodRepo.GetByID(*b.GoodID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Errorf("good not found with ID %d", *b.GoodID)
			_ = tx.Rollback()
			m.jsonResponseError(writer, errors.New("good not found"), http.StatusNotFound)
			return errors.New("good not found")
		}
		log.Errorf("error retrieving good %v", err)
		_ = tx.Rollback()
		m.jsonResponseError(writer, err, http.StatusInternalServerError)
		return err
	}

	if good.Stock < float32(b.Count) {
		log.Errorf("insufficient stock for good %d (have %.2f need %.2f)", *b.GoodID, good.Stock, float32(b.Count))
		_ = tx.Rollback()
		m.jsonResponseError(writer, errors.New("недостаточно остатков товара"), http.StatusBadRequest)
		return errors.New("insufficient stock")
	}

	good.Stock -= float32(b.Count)
	if err := tx.GoodRepo.Update(good); err != nil {
		log.Errorf("err update good %v", err)
		_ = tx.Rollback()
		m.jsonResponseError(writer, err, http.StatusInternalServerError)
		return err
	}

	return nil
}

// processBouquetItem handles processing of bouquet items
func (m *Manager) processBouquetItem(
	b *IncomingBouquet,
	orderGoods *[]*model.OrderGoods,
	tx *repository.TxFactory,
	writer http.ResponseWriter,
) error {
	// Handle bouquet items - GoodID is same with bouquet ID when source == "bouquets"
	*orderGoods = append(*orderGoods, &model.OrderGoods{
		GoodID:          nil,
		SyncedBouquetID: b.GoodID,
		Count:           b.Count,
		Place:           b.Place,
		ReservedStatus:  b.ReservedStatus,
		Blank:           b.Blanks,
	})

	// Validate GoodID is not nil (it represents bouquet ID in this case)
	if b.GoodID == nil {
		log.Errorf("GoodID is nil for bouquets source")
		_ = tx.Rollback()
		m.jsonResponseError(writer, errors.New("good_id is required for bouquets source"), http.StatusBadRequest)
		return errors.New("good_id is required for bouquets source")
	}

	// get bouquet_goods data by SyncedBouquetID
	bouquetGoodItems, err := m.bouquetRepo.GetByBouquetID(*b.GoodID)
	if err != nil {
		log.Errorf("failed to retrieve bouquet goods for bouquet ID %d: %v", *b.GoodID, err)
		_ = tx.Rollback()
		m.jsonResponseError(writer, errors.New("failed to retrieve bouquet goods"), http.StatusInternalServerError)
		return errors.New("failed to retrieve bouquet goods")
	}

	// discount goods count for each item in the bouquet
	for _, item := range bouquetGoodItems {
		required := float32(b.Count) * item.Count
		if item.Good.Stock < required {
			log.Errorf("insufficient stock for bouquet %d good %d (have %.2f need %.2f)", *b.GoodID, item.GoodID, item.Good.Stock, required)
			_ = tx.Rollback()
			m.jsonResponseError(writer, errors.New("недостаточно остатков по букету"), http.StatusBadRequest)
			return errors.New("insufficient bouquet stock")
		}
		item.Good.Stock -= required
		if err := tx.GoodRepo.Update(item.Good); err != nil {
			log.Errorf("err update good %v", err)
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return err
		}
	}

	return nil
}

// createBouquetsAndGoods creates order bouquets and goods with proper relationships
func (m *Manager) createBouquetsAndGoods(
	bouquets []*IncomingBouquetWithGoods,
	orderID int,
	tx *repository.TxFactory,
	writer http.ResponseWriter,
) ([]*model.OrderBouquet, error) {
	var createdBouquets []*model.OrderBouquet
	for _, bouquet := range bouquets {
		// Create the order bouquet first
		orderBouquet := &model.OrderBouquet{
			Name:    bouquet.Name,
			Count:   bouquet.Count,
			Place:   bouquet.Place,
			OrderID: orderID,
		}

		// Create the bouquet and get its ID
		createdBouquet, err := m.createOrderBouquet(orderBouquet, tx)
		if err != nil {
			log.Errorf("err create order bouquet %v", err)
			_ = tx.Rollback()
			m.jsonResponseError(writer, errors.New("err create order bouquet"), http.StatusInternalServerError)
			return nil, err
		}

		// Add to the list of created bouquets
		createdBouquets = append(createdBouquets, createdBouquet)

		// Now create the order goods with the bouquet ID
		for _, b := range bouquet.BouquetGoods {
			// Only process if GoodID has a valid value
			if m.isValidGoodID(b.GoodID) {
				orderGood := &model.OrderGoods{
					Count:          b.Count,
					Place:          b.Place,
					OrderID:        orderID,
					OrderBouquetID: &createdBouquet.ID, // Set the order bouquet ID
					ReservedStatus: b.ReservedStatus,
					Blank:          b.Blanks,
				}

				if b.Source == "goods" {
					orderGood.GoodID = b.GoodID
					orderGood.SyncedBouquetID = nil
				} else if b.Source == "bouquets" {
					orderGood.GoodID = nil
					orderGood.SyncedBouquetID = b.GoodID
				} else {
					log.Errorf("unknown or empty source type: %s", b.Source)
					_ = tx.Rollback()
					m.jsonResponseError(writer, errors.New("unknown source type"), http.StatusBadRequest)
					return nil, errors.New("unknown source type")
				}

				// Create the order good
				_, err := tx.OrderRepo.CreateOrderGoods(orderGood)
				if err != nil {
					log.Errorf("err create order goods %v", err)
					_ = tx.Rollback()
					m.jsonResponseError(writer, errors.New("err create order goods"), http.StatusInternalServerError)
					return nil, err
				}
			}
		}
	}
	return createdBouquets, nil
}

// createOrderBouquet creates an order bouquet and returns it with the generated ID
func (m *Manager) createOrderBouquet(orderBouquet *model.OrderBouquet, tx *repository.TxFactory) (*model.OrderBouquet, error) {
	return tx.OrderRepo.CreateOrderBouquet(orderBouquet)
}

// isValidGoodID safely checks if a GoodID pointer has a valid value
func (m *Manager) isValidGoodID(goodID *int) bool {
	log.Debugf("isValidGoodID called with pointer: %p", goodID)

	// Check if pointer is nil
	if goodID == nil {
		log.Debugf("goodID is nil, returning false")
		return false
	}

	// Check if the value is valid (greater than 0)
	value := *goodID
	log.Debugf("goodID value: %d, valid: %v", value, value > 0)
	return value > 0
}
