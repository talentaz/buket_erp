package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/julienschmidt/httprouter"
	"github.com/lib/pq"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
	"gorm.io/gorm"
)

type OrderUpdateReq struct {
	OrderSourceIDs pq.Int64Array `gorm:"type:int64[]" json:"order_source_ids"`
	DeliveryTypeID *int          `json:"delivery_type_id"`
	PaymentTypeID  *int          `json:"payment_type_id"`
	Cost           *string       `json:"cost"`
	PrePayment     *int          `json:"pre_payment"`
	AlreadyPaid    *bool         `json:"already_paid"`
	TimesOfDay     *string       `json:"times_of_day" enums:"morning,noon,evening"`
	Comment        *string       `json:"comment"`
	// client
	ClientID      *int    `json:"client_id"`
	ClientName    *string `json:"client_name"`
	ClientPhone   *string `json:"client_phone"`
	ClientTypeID  *int    `json:"client_type_id"`
	OrderStatusID int     `json:"order_status_id"`
	// Delivery
	Date              *string                      `json:"date" example:"2006-01-02"`
	DeliveryTime      *string                      `json:"delivery_time"`
	Incognito         *bool                        `json:"incognito"`
	IsRecipientClient *bool                        `json:"is_recipient_client"`
	RecipientID       *int                         `json:"recipient_id"`
	RecipientName     *string                      `json:"recipient_name"`
	DeliveryCost      *int                         `json:"delivery_cost"`
	Bouquets          *[]*IncomingBouquetWithGoods `json:"bouquets"`
	Coordinates       *string                      `json:"coordinates"`
	AddresseeName     *string                      `json:"addressee_name"`
	AddresseePhone    *string                      `json:"addressee_phone"`
	Address           *string                      `json:"address"`
	Entrance          *string                      `json:"entrance"`
	Flat              *string                      `json:"flat"`
	Floor             *string                      `json:"floor"`
	CourierID         *int                         `json:"courier_id"`
	IsPhoto           bool                         `json:"is_photo"`
	IsPhoneCall       bool                         `json:"is_phone_call"`
	IsReserved        *bool                        `json:"is_reserved"`

	TotalCostComment *string `json:"total_cost_comment"`
	StoreID          int     `json:"store_id"`
	ReservedStatus   *bool   `json:"reserved_status"`
}

// OrderUpdate
// @Tags orders
// @Description order create
// @Param message body OrderUpdateReq true "Update order req"
// @Accept  json
// @Produce  json
// @Success 200 {object} adapter.Order
// @Router /orders/{id} [post]
// @Security     ApiKeyAuth,
//
//nolint:funlen,gocyclo
func (m *Manager) OrderUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()
		req := &OrderUpdateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, errors.New("err update order"), http.StatusBadRequest)
			return
		}

		if err := validateOrderUpdateRequest(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		orderID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		order, err := m.orderRepo.GetByID(orderID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error order not found"), http.StatusNotFound)
				return
			}
			m.jsonResponseError(writer, errors.New("error get order"), http.StatusInternalServerError)
			return
		}

		// Create a clean order object without associations for main update
		// orderForUpdate := &model.Order{
		// 	ID:             order.ID,
		// 	OrderSourceIDs: order.OrderSourceIDs,
		// 	DeliveryTypeID: order.DeliveryTypeID,
		// 	Cost:           order.Cost,
		// 	PrePayment:     order.PrePayment,
		// 	AlreadyPaid:    order.AlreadyPaid,
		// 	ClientID:       order.ClientID,
		// 	ClientName:     order.ClientName,
		// 	ClientPhone:    order.ClientPhone,
		// 	ClientTypeID:   order.ClientTypeID,
		// 	UserID:         order.UserID,
		// 	PaymentTypeID:  order.PaymentTypeID,
		// 	OrderStatusID:  order.OrderStatusID,
		// 	Comment:        order.Comment,
		// 	CreatedAt:      order.CreatedAt,
		// 	Date:           order.Date,
		// 	DeliveryTime:   order.DeliveryTime,
		// 	TimesOfDay:     order.TimesOfDay,
		// 	// ... other main fields but NO Bouquets or OrderGoods
		// }

		fillUpdateRequest(order, req)

		if req.OrderStatusID != 0 {
			orderStatus, err := m.orderRepo.GetOrderStatusByID(req.OrderStatusID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					m.jsonResponseError(writer, errors.New("error order status not found"), http.StatusNotFound)
					return
				}
				m.jsonResponseError(writer, errors.New("error get order status"), http.StatusInternalServerError)
				return
			}

			order.OrderStatusID = orderStatus.ID
			order.OrderStatus = *orderStatus
		}

		if req.ClientID == nil {
			// check existing client by phone number
			var REGPhone sql.NullString
			// REGPhone = ExtractPhoneNumber("+7 (999) 999-99-99")
			REGPhone = ExtractPhoneNumber(*req.ClientPhone)
			ClientExist, err := tx.ClientRepo.ExistByPhoneNumber(REGPhone, *req.ClientPhone) //check existing client
			if err != nil {
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}

			if ClientExist.ID == 0 {
				if err != nil {
					log.Fatal(err)
				}
				client, err := tx.ClientRepo.Create(&model.Client{
					Name:         *req.ClientName,
					Phone:        *req.ClientPhone,
					Address:      *req.Address,
					Floor:        *req.Floor,
					FlatNumber:   *req.Flat,
					Entrance:     *req.Entrance,
					Active:       true,
					ClientTypeID: *req.ClientTypeID,
					CreatedAt:    time.Now(),
				})
				if err != nil {
					log.Errorf("err order - create client %v", err)
					_ = tx.Rollback()
					m.jsonResponseError(writer, errors.New("err create client"), http.StatusInternalServerError)
					return
				}
				order.ClientID = &client.ID

			} else {
				order.ClientID = &ClientExist.ID
			}
		}

		if req.RecipientID == nil {
			// check existing client by phone number
			var REGPhone sql.NullString
			// REGPhone = ExtractPhoneNumber("+7 (999) 999-99-99")
			REGPhone = ExtractPhoneNumber(*req.AddresseePhone)
			ClientExist, err := tx.ClientRepo.ExistByPhoneNumber(REGPhone, *req.AddresseePhone) //check existing client
			if err != nil {
				_ = tx.Rollback()
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}

			if ClientExist.ID == 0 {
				if err != nil {
					log.Fatal(err)
				}
				recipientClient := &model.Client{
					Name:         *req.RecipientName,
					Phone:        *req.AddresseePhone,
					Address:      *req.Address,
					Floor:        *req.Floor,
					FlatNumber:   *req.Flat,
					Entrance:     *req.Entrance,
					Active:       true,
					ClientTypeID: 1, // individual type
					CreatedAt:    time.Now(),
				}

				recipient, err := tx.ClientRepo.Create(recipientClient)
				if err != nil {
					log.Errorf("err order - create recipient client %v", err)
					_ = tx.Rollback()
					m.jsonResponseError(writer, errors.New("err create client"), http.StatusInternalServerError)
					return
				}
				order.RecipientID = &recipient.ID
				order.Recipient = recipient

			} else {
				order.ClientID = &ClientExist.ID
			}
		}

		if *req.Bouquets != nil {
			// First delete existing bouquets and order goods
			if err := m.deleteExistingBouquetsAndGoods(order.ID, tx); err != nil {
				log.Errorf("err delete existing bouquets and goods %v", err)
				_ = tx.Rollback()
				m.jsonResponseError(writer, errors.New("err delete existing bouquets and goods"), http.StatusInternalServerError)
				return
			}

			// Process bouquets and order goods
			if err := m.processBouquetsAndGoods(*req.Bouquets, order, tx); err != nil {
				log.Errorf("err process bouquets and goods %v", err)
				_ = tx.Rollback()
				m.jsonResponseError(writer, errors.New("err process bouquets and goods"), http.StatusInternalServerError)
				return
			}
		}

		// get order list before update data
		oldOrder, err := m.orderRepo.GetByID(orderID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error order not found"), http.StatusNotFound)
				return
			}

			m.jsonResponseError(writer, errors.New("error get order"), http.StatusInternalServerError)
			return
		}

		order.CourierID = req.CourierID
		order.IsPhoto = req.IsPhoto
		order.IsPhoneCall = req.IsPhoneCall
		//order.UserID = oldOrder.UserID
		// Update main order (without associations, bouquets and goods are handled separately)
		if errUpdateOrder := tx.OrderRepo.Update(order, false); errUpdateOrder != nil {
			log.Errorf("err update order %v", errUpdateOrder)
			_ = tx.Rollback()
			m.jsonResponseError(writer, errors.New("err update order"), http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		// get order list after update
		newOrder, err := m.orderRepo.GetByID(orderID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error order not found"), http.StatusNotFound)
				return
			}
			m.jsonResponseError(writer, errors.New("error get order"), http.StatusInternalServerError)
			return
		}

		err = m.changedHistory(oldOrder, newOrder, currentUser.ID)
		if err != nil {
			m.jsonResponseError(writer, errors.New("error creating history"), http.StatusInternalServerError)
		}

		// bit24 sync order (REST: status only)
		if newOrder.BitOrderID != 0 && req.OrderStatusID != 0 {
			if err := m.setBitrixOrderStatus(newOrder.BitOrderID, req.OrderStatusID); err != nil {
				log.Errorf("err update order status to B24 %v", err)
				m.jsonResponseError(writer, errors.New("err update order status to B24"), http.StatusInternalServerError)
				return
			}
		}

		m.jsonResponse(writer, http.StatusOK, newOrder)
	}
}

func (m *Manager) updateOrderB24(bitOrderID int, bitOrder *B24Order, client *Client, recipient *Recipient, bouquetComment string) error {
	// Connect to the Bit24 table
	db, err := m.B24Connect()
	if err != nil {
		return fmt.Errorf("Faild connect to B24 database: %v", err)
	}
	defer db.Close()
	var newClientID int64

	// Check existing client by phone number
	ClientID, err := m.existingClient(client.Phone.String)
	if err != nil {
		return fmt.Errorf("Failed to check client existence: %v", err)
	}

	if ClientID == 0 {
		// Create a new
		email := client.Phone.String + "@buket-ug.ru"
		query := "INSERT INTO b_user (NAME, ACTIVE, LOGIN, EMAIL, PERSONAL_PHONE, PERSONAL_BIRTHDATE, DATE_REGISTER) VALUES (?, ?, ?, ?, ?, ?, ?)"
		result, err := db.Exec(query, client.Name, "Y", email, email, client.Phone.String, client.BirthDay, time.Now())
		if err != nil {
			return fmt.Errorf("Failed to create a new client: %v", err)
		}

		// Get the ID of the newly inserted client
		newClientID, err = result.LastInsertId()
		if err != nil {
			return fmt.Errorf("Failed to get the ID of the newly inserted client: %v", err)
		}
	} else {
		newClientID = ClientID
	}
	paySystemID := getPaySystemID(bitOrder.PaymentTypeID)
	//update order data to b24 table
	updateOrderQuery := "UPDATE b_sale_order SET PAYED = ?, ALLOW_DELIVERY = ?, PRICE_DELIVERY = ?, PRICE = ?, SUM_PAID = ?, USER_ID = ?, DATE_UPDATE = ?, USER_DESCRIPTION =?, PAY_SYSTEM_ID =? WHERE ID = ?"
	_, err = db.Exec(updateOrderQuery, bitOrder.Paid, bitOrder.AllowDelivery, bitOrder.PriceDelivery, bitOrder.SumPaid, bitOrder.SumPaid, newClientID, time.Now(), bouquetComment, paySystemID, bitOrderID)
	if err != nil {
		return fmt.Errorf("Failed to update order data: %v", err)
	}

	clientEmail, err := getClientEmail(db, newClientID)
	if err != nil {
		log.Fatalf("Failed to get client email: %v", err)
	}
	// Define a list of properties with dynamic values for NAME, VALUE, and CODE
	properties := []struct {
		OrderPropsID int
		Name         string
		Value        string
		Code         string
	}{
		{OrderPropsID: 47, Name: "Дата", Value: recipient.Date.String, Code: "DATE"},
		{OrderPropsID: 56, Name: "E-mail", Value: clientEmail, Code: "EMAIL"},
		{OrderPropsID: 48, Name: "Имя", Value: client.Name.String, Code: "NAME"},
		{OrderPropsID: 50, Name: "Ваш телефон", Value: client.Phone.String, Code: "PHONE"},
		{OrderPropsID: 52, Name: "Имя получателя", Value: recipient.AddresseeName.String, Code: "RECIPIENT_NAME"},
		{OrderPropsID: 55, Name: "Адрес", Value: recipient.Address.String, Code: "ADDRESS"},
		{OrderPropsID: 59, Name: "Время", Value: recipient.Time.String, Code: "TIME"},
		{OrderPropsID: 60, Name: "Телефон получателя", Value: recipient.AddresseePhone.String, Code: "dostPHONE"},
		{OrderPropsID: 62, Name: "Этаж", Value: recipient.Floor.String, Code: "Floor"},
		{OrderPropsID: 44, Name: "Квартира / Офис", Value: recipient.Flat.String, Code: "FLAT"},
		{OrderPropsID: 45, Name: "Подъезд", Value: recipient.Entrance.String, Code: "ENTRANCE"},
	}

	// Check if the order_id already exists in the b_sale_order_props_value table
	checkOrderPropsQuery := "SELECT COUNT(*) FROM b_sale_order_props_value WHERE ORDER_ID = ?"
	var count int
	err = db.QueryRow(checkOrderPropsQuery, bitOrderID).Scan(&count)
	if err != nil {
		return fmt.Errorf("Failed to check order props data: %v", err)
	}

	if count > 0 {
		// Update existing order properties
		updateOrderPropsQuery := "UPDATE b_sale_order_props_value SET ORDER_PROPS_ID = ?, VALUE = ? WHERE ORDER_ID = ? AND CODE = ?"
		for _, prop := range properties {
			_, err = db.Exec(updateOrderPropsQuery, prop.OrderPropsID, prop.Value, bitOrderID, prop.Code)
			if err != nil {
				return fmt.Errorf("Failed to update order props data: %v", err)
			}
		}
	} else {
		// Insert order properties if they do not exist
		insertOrderProps := "INSERT INTO b_sale_order_props_value (ORDER_ID, ORDER_PROPS_ID, NAME, VALUE, CODE, ENTITY_ID, ENTITY_TYPE) VALUES (?, ?, ?, ?, ?, ?, ?)"
		for _, prop := range properties {
			_, err = db.Exec(insertOrderProps, bitOrderID, prop.OrderPropsID, prop.Name, prop.Value, prop.Code, bitOrderID, "ORDER")
			if err != nil {
				return fmt.Errorf("Failed to insert order props data: %v", err)
			}
		}
	}
	var datePaid interface{}
	if bitOrder.Paid == "Y" {
		datePaid = time.Now()
	} else {
		datePaid = nil
	}
	paymentName, _ := getPaymentName(db, paySystemID)

	query := "UPDATE b_sale_order_payment SET PAID = ?, DATE_PAID = ?, PAY_SYSTEM_ID = ?, SUM = ?, PAY_SYSTEM_NAME = ? WHERE ORDER_ID = ?"
	_, err = db.Exec(query, bitOrder.Paid, datePaid, paySystemID, bitOrder.SumPaid, paymentName, bitOrderID)
	if err != nil {
		return fmt.Errorf("Failed to update payment data: %v", err)
	}
	return nil
}

func (m *Manager) changedHistory(oldOrder *model.Order, newOrder *model.Order, updatedID int) error {
	changeHistory := model.ChangeHistory{
		ChangeContents: "",
		BizID:          newOrder.ID,
		Type:           "orders",
		UpdatedBy:      updatedID,
		UpdatedAt:      time.Now(),
	}

	// if *oldOrder.ClientID != 0 && *newOrder.ClientID != 0 {
	if *oldOrder.ClientID != *newOrder.ClientID {
		changeHistory.ChangeContents += fmt.Sprintf("Client (%v to %v), ", oldOrder.Client.Name, newOrder.Client.Name)
	}

	if *oldOrder.ClientName != *newOrder.ClientName {
		changeHistory.ChangeContents += fmt.Sprintf("ClientName (%v to %v), ", *oldOrder.ClientName, *newOrder.ClientName)
	}
	if *oldOrder.ClientPhone != *newOrder.ClientPhone {
		changeHistory.ChangeContents += fmt.Sprintf("ClientPhone (%v to %v), ", *oldOrder.ClientPhone, *newOrder.ClientPhone)
	}
	// }

	// if *oldOrder.RecipientID != 0 && *newOrder.RecipientID != 0 {
	if *oldOrder.RecipientID != *newOrder.RecipientID {
		changeHistory.ChangeContents += fmt.Sprintf("Recipient (%v to %v), ", oldOrder.Recipient.Name, newOrder.Recipient.Name)
	}
	// }

	if oldOrder.Address != newOrder.Address {
		changeHistory.ChangeContents += fmt.Sprintf("Address (%v to %v), ", oldOrder.Address, newOrder.Address)
	}

	if oldOrder.AddresseeName != newOrder.AddresseeName {
		changeHistory.ChangeContents += fmt.Sprintf("AddresseeName (%v to %v), ", oldOrder.AddresseeName, newOrder.AddresseeName)
	}

	if oldOrder.AddresseePhone != newOrder.AddresseePhone {
		changeHistory.ChangeContents += fmt.Sprintf("AddresseePhone (%v to %v), ", oldOrder.AddresseePhone, newOrder.AddresseePhone)
	}

	if oldOrder.Entrance != newOrder.Entrance {
		changeHistory.ChangeContents += fmt.Sprintf("Entrance (%v to %v), ", oldOrder.Entrance, newOrder.Entrance)
	}

	if oldOrder.Flat != newOrder.Flat {
		changeHistory.ChangeContents += fmt.Sprintf("Entrance (%v to %v), ", oldOrder.Flat, newOrder.Flat)
	}

	if oldOrder.Floor != newOrder.Floor {
		changeHistory.ChangeContents += fmt.Sprintf("Entrance (%v to %v), ", oldOrder.Floor, newOrder.Floor)
	}

	// if oldOrder.OrderSource != newOrder.OrderSource {
	// 	changeHistory.ChangeContents += fmt.Sprintf("OrderSource(%v to %v), ", oldOrder.OrderSource, newOrder.OrderSource)
	// }

	if oldOrder.DeliveryTypeID != newOrder.DeliveryTypeID {
		changeHistory.ChangeContents += fmt.Sprintf("DeliveryType(%v to %v), ", oldOrder.DeliveryTypeID, newOrder.DeliveryTypeID)

		if newOrder.DeliveryTypeID == 2 { //if type is delivery
			if oldOrder.Incognito != newOrder.Incognito {
				changeHistory.ChangeContents += fmt.Sprintf("Incognito(%v to %v), ", oldOrder.Incognito, newOrder.Incognito)
			}

			if *newOrder.RecipientID != 0 {
				// get recipient client
				// in here
				//
				if oldOrder.RecipientID != newOrder.RecipientID {
					changeHistory.ChangeContents += fmt.Sprintf("RecipientID(%v to %v), ", oldOrder.RecipientID, newOrder.RecipientID)
				}
			}
			if oldOrder.Coordinates != newOrder.Coordinates {
				changeHistory.ChangeContents += fmt.Sprintf("Coordinates(%v to %v), ", oldOrder.Coordinates, newOrder.Coordinates)
			}
		}
	}

	if oldOrder.CourierID != newOrder.CourierID {

		var oldCourierName, newCourierName string

		if oldOrder.Courier != nil {
			oldCourierName = oldOrder.Courier.Name
		}

		if newOrder.Courier != nil {
			newCourierName = newOrder.Courier.Name
		}

		changeHistory.ChangeContents += fmt.Sprintf("Courier(%v to %v), ", oldCourierName, newCourierName)
	}

	if len(oldOrder.Bouquets) == len(newOrder.Bouquets) {
		for i := range oldOrder.Bouquets {
			if oldOrder.Bouquets[i].Name != newOrder.Bouquets[i].Name {
				changeHistory.ChangeContents += fmt.Sprintf("Bouquet %d - Name (%v to %v), ", i+1, oldOrder.Bouquets[i].Name, newOrder.Bouquets[i].Name)
			}
			if oldOrder.Bouquets[i].Count != newOrder.Bouquets[i].Count {
				changeHistory.ChangeContents += fmt.Sprintf("Bouquet %d - Count (%v to %v), ", i+1, oldOrder.Bouquets[i].Count, newOrder.Bouquets[i].Count)
			}
			if oldOrder.Bouquets[i].Place != newOrder.Bouquets[i].Place {
				changeHistory.ChangeContents += fmt.Sprintf("Bouquet %d - Place (%v to %v), ", i+1, oldOrder.Bouquets[i].Place, newOrder.Bouquets[i].Place)
			}
		}
	} else {
		if len(oldOrder.Bouquets) > len(newOrder.Bouquets) {
			changeHistory.ChangeContents += "Old bouquets were deleted: "
			for i := range oldOrder.Bouquets {
				found := false
				for j := range newOrder.Bouquets {
					if oldOrder.Bouquets[i].Name == newOrder.Bouquets[j].Name {
						found = true
						if oldOrder.Bouquets[i].Count != newOrder.Bouquets[j].Count {
							changeHistory.ChangeContents += fmt.Sprintf("'%s' (Count: %d to %d), ", oldOrder.Bouquets[i].Name, oldOrder.Bouquets[i].Count, newOrder.Bouquets[j].Count)
						}
						break
					}
				}
				if !found {
					changeHistory.ChangeContents += fmt.Sprintf("'%s' (Count: %d), ", oldOrder.Bouquets[i].Name, oldOrder.Bouquets[i].Count)
				}
			}
		} else {
			changeHistory.ChangeContents += "New bouquets were created: "
			for i := range newOrder.Bouquets {
				found := false
				for j := range oldOrder.Bouquets {
					if newOrder.Bouquets[i].Name == oldOrder.Bouquets[j].Name {
						found = true
						if newOrder.Bouquets[i].Count != oldOrder.Bouquets[j].Count {
							changeHistory.ChangeContents += fmt.Sprintf("'%s' (Count: %d to %d), ", newOrder.Bouquets[i].Name, oldOrder.Bouquets[j].Count, newOrder.Bouquets[i].Count)
						}
						break
					}
				}
				if !found {
					changeHistory.ChangeContents += fmt.Sprintf("'%s' (Count: %d), ", newOrder.Bouquets[i].Name, newOrder.Bouquets[i].Count)
				}
			}
		}
	}

	if oldOrder.DeliveryTime != newOrder.DeliveryTime {
		changeHistory.ChangeContents += fmt.Sprintf("DeliveryTime(%v to %v), ", oldOrder.DeliveryTime, newOrder.DeliveryTime)
	}

	if oldOrder.TimesOfDay != newOrder.TimesOfDay {
		changeHistory.ChangeContents += "TimesOfDay("

		switch oldOrder.TimesOfDay {
		case model.MorningTimesOfDayType:
			changeHistory.ChangeContents += "Утро to "
		case model.NoonTimesOfDayType:
			changeHistory.ChangeContents += "День to "
		case model.EveningTimesOfDayType:
			changeHistory.ChangeContents += "Вечер to "
		default:
			changeHistory.ChangeContents += "Undefined Times of Day to "
		}

		switch newOrder.TimesOfDay {
		case model.MorningTimesOfDayType:
			changeHistory.ChangeContents += "Утро), "
		case model.NoonTimesOfDayType:
			changeHistory.ChangeContents += "День), "
		case model.EveningTimesOfDayType:
			changeHistory.ChangeContents += "Вечер), "
		default:
			changeHistory.ChangeContents += "Undefined Times of Day), "
		}
	}

	if oldOrder.OrderStatusID != newOrder.OrderStatusID {
		changeHistory.ChangeContents += "Status("
		switch oldOrder.OrderStatusID {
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
			changeHistory.ChangeContents += string(oldOrder.OrderStatusID) + " to "
		}

		switch newOrder.OrderStatusID {
		case 2: //complted
			changeHistory.ChangeContents += "Выполнен), "
		case 1: //accepted
			changeHistory.ChangeContents += "Принят), "
		case 7: //additional order
			changeHistory.ChangeContents += "Дозаказ), "
		case 4: //deliverd status
			changeHistory.ChangeContents += "Доставлен), "
		case 3: // deliverd for status
			changeHistory.ChangeContents += "Отдан в доставку), "
		case 5: // canceled
			changeHistory.ChangeContents += "Отменен), "
		case 6:
			changeHistory.ChangeContents += "Завершен), "
		default:
			changeHistory.ChangeContents += string(newOrder.OrderStatusID) + "), "
		}
	}

	if oldOrder.DeliveryComment != newOrder.DeliveryComment {
		changeHistory.ChangeContents += fmt.Sprintf("комментарий о доставке:(%v) ", newOrder.DeliveryComment)
	}

	if *oldOrder.Cost != *newOrder.Cost {
		changeHistory.ChangeContents += fmt.Sprintf("Cost(%s to %s), ", *oldOrder.Cost, *newOrder.Cost)
	}

	if oldOrder.PrePayment != newOrder.PrePayment {
		changeHistory.ChangeContents += fmt.Sprintf("PrePayment(%v to %v), ", oldOrder.PrePayment, newOrder.PrePayment)
	}

	if oldOrder.PaymentTypeID != nil && newOrder.PaymentTypeID != nil && *oldOrder.PaymentTypeID != *newOrder.PaymentTypeID {
		paymentTypes, err := m.paymentTypeRepo.List()
		if err != nil {
			return err
		}

		var oldPaymentType, newPaymentType string

		for _, paymentType := range paymentTypes {
			if paymentType.ID == *oldOrder.PaymentTypeID {
				oldPaymentType = paymentType.Name
			}
			if paymentType.ID == *newOrder.PaymentTypeID {
				newPaymentType = paymentType.Name
			}
		}

		changeHistory.ChangeContents += fmt.Sprintf("PaymentType(%v to %v), ", oldPaymentType, newPaymentType)
	}

	if oldOrder.AlreadyPaid != newOrder.AlreadyPaid {
		changeHistory.ChangeContents += fmt.Sprintf("AlreadyPaid(%v to %v), ", oldOrder.AlreadyPaid, newOrder.AlreadyPaid)
	}

	if oldOrder.Comment != newOrder.Comment {
		changeHistory.ChangeContents += fmt.Sprintf("Comment(%v to %v), ", oldOrder.Comment, newOrder.Comment)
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
func fillUpdateRequest(order *model.Order, req *OrderUpdateReq) {
	if req.ClientID != nil {
		order.ClientID = req.ClientID
	}

	if req.ClientName != nil {
		order.ClientName = req.ClientName
	}

	if req.ClientPhone != nil {
		order.ClientPhone = req.ClientPhone
	}

	if req.ClientTypeID != nil {
		order.ClientTypeID = req.ClientTypeID
	}

	if req.OrderSourceIDs != nil {
		order.OrderSourceIDs = req.OrderSourceIDs
	}

	if req.DeliveryTypeID != nil {
		order.DeliveryTypeID = *req.DeliveryTypeID
	}

	if req.OrderStatusID != 0 {
		order.OrderStatusID = req.OrderStatusID
	}

	if req.Cost != nil {
		order.Cost = req.Cost
	}

	if req.PrePayment != nil {
		order.PrePayment = *req.PrePayment
	}

	if req.PaymentTypeID != nil {
		order.PaymentTypeID = req.PaymentTypeID
	}

	if req.AlreadyPaid != nil {
		order.AlreadyPaid = *req.AlreadyPaid
	}

	if req.Comment != nil {
		order.Comment = *req.Comment
	}

	if req.Date != nil {
		var date time.Time
		date, _ = time.Parse(layoutISO, *req.Date)
		order.Date = date
	}

	if req.DeliveryTime != nil {
		order.DeliveryTime = *req.DeliveryTime
	}

	if req.TimesOfDay != nil {
		order.TimesOfDay = model.TimesOfDayType(*req.TimesOfDay)
	}

	if req.Incognito != nil {
		order.Incognito = *req.Incognito
	}

	if req.IsRecipientClient != nil {
		order.IsRecipientClient = *req.IsRecipientClient
	}

	if req.RecipientID != nil {
		order.RecipientID = req.RecipientID
	}

	if req.RecipientName != nil {
		order.AddresseeName = *req.AddresseeName
	}

	if req.AddresseePhone != nil {
		order.AddresseePhone = *req.AddresseePhone
	}

	if req.DeliveryCost != nil {
		order.DeliveryCost = *req.DeliveryCost
	}

	if req.Coordinates != nil {
		order.Coordinates = *req.Coordinates
	}

	if req.AddresseeName != nil {
		order.AddresseeName = *req.AddresseeName
	}
	if req.AddresseePhone != nil {
		order.AddresseePhone = *req.AddresseePhone
	}
	if req.Address != nil {
		order.Address = *req.Address
	}
	if req.Entrance != nil {
		order.Entrance = *req.Entrance
	}
	if req.Flat != nil {
		order.Flat = *req.Flat
	}
	if req.Floor != nil {
		order.Floor = *req.Floor
	}
	if req.TotalCostComment != nil {
		order.TotalCostComment = *req.TotalCostComment
	}
	if req.IsReserved != nil {
		order.IsReserved = *req.IsReserved
	}
	if req.StoreID != 0 {
		order.StoreID = req.StoreID
	}
}

// processBouquetsAndGoods processes bouquets and their associated goods for order updates
// Uses the existing processIndividualGood and processBouquetItem methods for stock management
func (m *Manager) processBouquetsAndGoods(bouquets []*IncomingBouquetWithGoods, order *model.Order, tx *repository.TxFactory) error {
	orderBouquets := make([]*model.OrderBouquet, 0)
	orderGoods := make([]*model.OrderGoods, 0)

	for _, bouquet := range bouquets {
		// Create the main bouquet first and get the ID
		orderBouquet := &model.OrderBouquet{
			OrderID: order.ID,
			Name:    bouquet.Name,
			Count:   bouquet.Count,
			Place:   bouquet.Place,
			Done:    bouquet.Done, // Default to false for new bouquets
		}

		// Create the bouquet in database to get the ID
		createdBouquet, err := tx.OrderRepo.CreateOrderBouquet(orderBouquet)
		if err != nil {
			log.Errorf("err create order bouquet %v", err)
			return err
		}

		orderBouquets = append(orderBouquets, createdBouquet)

		// Process the bouquet_goods array using existing methods
		for _, b := range bouquet.BouquetGoods {
			// Only process if GoodID has a valid value
			if m.isValidGoodID(b.GoodID) {
				// Use existing methods for stock management
				if b.Source == "goods" {
					if err := m.processIndividualGoodForUpdate(b, &orderGoods, order.ID, &createdBouquet.ID, tx); err != nil {
						return err
					}
				} else if b.Source == "bouquets" {
					if err := m.processBouquetItemForUpdate(b, &orderGoods, order.ID, &createdBouquet.ID, tx); err != nil {
						return err
					}
				} else {
					log.Errorf("unknown or empty source type: %s", b.Source)
					return errors.New("unknown source type")
				}
			}
		}
	}

	// Set the bouquets and order goods to the order (for response purposes)
	order.Bouquets = orderBouquets
	order.OrderGoods = orderGoods

	return nil
}

// deleteExistingBouquetsAndGoods deletes existing bouquets and order goods for an order
// and restores stock for the deleted goods
func (m *Manager) deleteExistingBouquetsAndGoods(orderID int, tx *repository.TxFactory) error {
	// First, get existing order goods to restore stock
	existingOrderGoods, err := tx.OrderRepo.OrderGoodsByOrderID(orderID)
	if err != nil {
		log.Errorf("err get existing order goods %v", err)
		return err
	}

	// Restore stock for existing order goods
	for _, orderGood := range existingOrderGoods {
		if err := m.restoreStockForOrderGood(orderGood, tx); err != nil {
			log.Errorf("err restore stock for order good %v", err)
			return err
		}
	}

	// Delete existing order goods first (due to foreign key constraints)
	if err := tx.OrderRepo.DeleteOrderGoodsByOrderID(orderID); err != nil {
		return err
	}

	// Delete existing order bouquets
	if err := tx.OrderRepo.DeleteOrderBouquetsByOrderID(orderID); err != nil {
		return err
	}

	return nil
}

// processIndividualGoodForUpdate handles processing of individual goods for order updates
// Similar to processIndividualGood but includes order_bouquet_id and creates the record in DB
func (m *Manager) processIndividualGoodForUpdate(
	b *IncomingBouquet,
	orderGoods *[]*model.OrderGoods,
	orderID int,
	orderBouquetID *int,
	tx *repository.TxFactory,
) error {
	// Validate GoodID is not nil
	if b.GoodID == nil {
		log.Errorf("GoodID is nil for goods source")
		return errors.New("good_id is required for goods source")
	}

	// Create order good with bouquet relationship
	orderGood := &model.OrderGoods{
		GoodID:          b.GoodID,
		SyncedBouquetID: nil,
		Count:           b.Count,
		Place:           b.Place,
		OrderID:         orderID,
		OrderBouquetID:  orderBouquetID,
		Done:            b.Done,
		IsBackCharge:    b.IsBackCharge,
		ReservedStatus:  b.ReservedStatus,
		Blank:           b.Blanks,
	}

	// Create the order good in database
	createdOrderGood, err := tx.OrderRepo.CreateOrderGoods(orderGood)
	if err != nil {
		log.Errorf("err create order goods %v", err)
		return err
	}

	*orderGoods = append(*orderGoods, createdOrderGood)

	// Discount goods count (same logic as original processIndividualGood)
	good, err := tx.GoodRepo.GetByID(*b.GoodID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Errorf("good not found with ID %d", *b.GoodID)
			return errors.New("good not found")
		}
		log.Errorf("error retrieving good %v", err)
		return err
	}

	good.Stock -= float32(b.Count)
	if err := tx.GoodRepo.Update(good); err != nil {
		log.Errorf("err update good %v", err)
		return err
	}

	return nil
}

// processBouquetItemForUpdate handles processing of bouquet items for order updates
// Similar to processBouquetItem but includes order_bouquet_id and creates the record in DB
func (m *Manager) processBouquetItemForUpdate(
	b *IncomingBouquet,
	orderGoods *[]*model.OrderGoods,
	orderID int,
	orderBouquetID *int,
	tx *repository.TxFactory,
) error {
	// Validate GoodID is not nil (it represents bouquet ID in this case)
	if b.GoodID == nil {
		log.Errorf("GoodID is nil for bouquets source")
		return errors.New("good_id is required for bouquets source")
	}

	// Create order good with bouquet relationship
	orderGood := &model.OrderGoods{
		GoodID:          nil,
		SyncedBouquetID: b.GoodID,
		Count:           b.Count,
		Place:           b.Place,
		OrderID:         orderID,
		OrderBouquetID:  orderBouquetID,
		Done:            b.Done,
		IsBackCharge:    b.IsBackCharge,
		ReservedStatus:  b.ReservedStatus,
		Blank:           b.Blanks,
	}

	// Create the order good in database
	createdOrderGood, err := tx.OrderRepo.CreateOrderGoods(orderGood)
	if err != nil {
		log.Errorf("err create order goods %v", err)
		return err
	}

	*orderGoods = append(*orderGoods, createdOrderGood)

	// Get bouquet_goods data by SyncedBouquetID and discount stock (same logic as original processBouquetItem)
	bouquetGoodItems, err := m.bouquetRepo.GetByBouquetID(*b.GoodID)
	if err != nil {
		log.Errorf("failed to retrieve bouquet goods for bouquet ID %d: %v", *b.GoodID, err)
		return errors.New("failed to retrieve bouquet goods")
	}

	// Discount goods count for each item in the bouquet
	for _, item := range bouquetGoodItems {
		item.Good.Stock -= float32(b.Count * int(item.Count))
		if err := tx.GoodRepo.Update(item.Good); err != nil {
			log.Errorf("err update good %v", err)
			return err
		}
	}

	return nil
}

// restoreStockForOrderGood restores stock when deleting an order good
func (m *Manager) restoreStockForOrderGood(orderGood *model.OrderGoods, tx *repository.TxFactory) error {
	if orderGood.GoodID != nil {
		// Handle individual goods - restore stock
		good, err := tx.GoodRepo.GetByID(*orderGood.GoodID)
		if err != nil {
			log.Errorf("error retrieving good for stock restore %v", err)
			return err
		}

		good.Stock += float32(orderGood.Count)
		if err := tx.GoodRepo.Update(good); err != nil {
			log.Errorf("err update good stock %v", err)
			return err
		}
	} else if orderGood.SyncedBouquetID != nil {
		// Handle bouquet items - restore stock for each item in the bouquet
		bouquetGoodItems, err := m.bouquetRepo.GetByBouquetID(*orderGood.SyncedBouquetID)
		if err != nil {
			log.Errorf("failed to retrieve bouquet goods for stock restore %v", err)
			return err
		}

		// Restore stock for each item in the bouquet
		for _, item := range bouquetGoodItems {
			item.Good.Stock += float32(orderGood.Count * int(item.Count))
			if err := tx.GoodRepo.Update(item.Good); err != nil {
				log.Errorf("err update good stock %v", err)
				return err
			}
		}
	}

	return nil
}

//nolint:dupl
func validateOrderUpdateRequest(req *OrderUpdateReq) error {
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
		//validation.Field(&req.RecipientClientType, validation.In(
		//	string(model.IndividualClientType),
		//	string(model.LegalClientType),
		//	string(model.OurClientType),
		//	string(model.CounterPartyClientType),
		//)),
	)
}
