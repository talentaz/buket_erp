package app

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/lib/pq"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"

	"github.com/julienschmidt/httprouter"
)

type B24Order struct {
	ID                int
	Paid              string
	StatusID          string
	DeliveryID        int
	AlreadyPaid       string
	AllowDelivery     string
	PriceDelivery     float32
	Price             float64
	UserID            int
	SumPaid           float32
	DateInsert        string
	DateAllowDelivery string
	Comment           string
	PaymentTypeID     *int
}
type Client struct {
	Name         sql.NullString
	LastName     sql.NullString
	Active       sql.NullString
	Phone        sql.NullString
	BirthDay     sql.NullString
	RegisterDate sql.NullString
}

type Recipient struct {
	AddresseeName  sql.NullString
	AddresseePhone sql.NullString
	Address        sql.NullString
	Entrance       sql.NullString
	Flat           sql.NullString
	Floor          sql.NullString
	Date           sql.NullString
	Time           sql.NullString
}

func (m *Manager) B24Connect() (*sql.DB, error) {
	// Create a DSN (Data Source Name) for the database connection
	setting, err := m.settingRemoteRepo.GetByID(1)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve settings: %v", err)
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s", setting.User, setting.Password, setting.Host, setting.DB)

	// Open a connection to the MySQL database
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %v", err)
	}

	// Test the database connection
	if err := db.Ping(); err != nil {
		db.Close()      // Close the connection before returning the error
		return nil, err // Return the error to be handled where this function is called
	}

	fmt.Println("Connected to the MySQL database")
	return db, nil
}

func (m *Manager) BitOrderCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		log.Println("HTTP BitOrderCreate called")

		currentUser, err := m.currentUser(request)
		if err != nil {
			m.jsonResponseError(writer, errors.New("internal err"), http.StatusInternalServerError)
			return
		}

		err = m.ProcessBitOrderCreateREST(currentUser.ID)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
		} else {
			m.jsonResponse(writer, http.StatusOK, "Orders processed successfully")
		}
	}
}

func (m *Manager) ProcessBitOrderCreateREST(userID int) error {
	startID, err := m.orderRepo.LatestOrderID()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("not found")
		}
		return errors.New("error get order")
	}

	var listResp struct {
		Orders []map[string]any `json:"orders"`
	}
	_, err = m.bitrixCall("sale.order.list", map[string]any{
		"filter": map[string]any{
			">ID":         startID,
			"!=STATUS_ID": "A",
		},
		"order":  map[string]any{"ID": "ASC"},
		"select": []string{"ID", "STATUS_ID", "PRICE", "PRICE_DELIVERY", "USER_ID", "DATE_INSERT", "SUM_PAID", "DELIVERY_ID"},
	}, &listResp)
	if err != nil {
		return err
	}

	if len(listResp.Orders) == 0 {
		return nil
	}

	for _, o := range listResp.Orders {
		orderID := toInt(o["id"])
		if orderID == 0 {
			orderID = toInt(o["ID"])
		}
		if orderID == 0 {
			continue
		}

		var orderResp map[string]any
		if _, err := m.bitrixCall("sale.order.get", map[string]any{"id": orderID}, &orderResp); err != nil {
			return err
		}
		orderMap, _ := orderResp["order"].(map[string]any)

		props := []map[string]any{}
		if pv, ok := orderMap["propertyValues"].([]any); ok {
			for _, item := range pv {
				if m, ok := item.(map[string]any); ok {
					props = append(props, m)
				}
			}
		}

		getProp := func(code string) string {
			for _, p := range props {
				if strings.EqualFold(toString(p["code"]), code) {
					v := p["value"]
					if arr, ok := v.([]any); ok {
						if len(arr) > 0 {
							return toString(arr[0])
						}
					}
					return toString(v)
				}
			}
			return ""
		}

		clientPhone := getProp("PHONE")
		clientName := getProp("NAME")
		if clientName == "" {
			clientName = getProp("FIO")
		}

		recipientName := getProp("RECIPIENT_NAME")
		recipientPhone := getProp("dostPHONE")
		address := getProp("ADDRESS")
		entrance := getProp("ENTRANCE")
		flat := getProp("FLAT")
		floor := getProp("FLOOR")
		deliveryTime := getProp("TIME")
		deliveryDateStr := getProp("DATE")

		comment := ""
		wishes := getProp("WISHES")
		if wishes != "" {
			comment = "WISHES: " + wishes
		}
		postcard := getProp("POSTCARD_TEXT")
		if postcard != "" {
			if comment != "" {
				comment += " "
			}
			comment += "POSTCARD_TEXT: " + postcard
		}

		var date time.Time
		if deliveryDateStr != "" {
			if t, err := time.Parse(layoutDMY, deliveryDateStr); err == nil {
				date = t
			} else if t, err := time.Parse(layoutISO, deliveryDateStr); err == nil {
				date = t
			}
		}
		if date.IsZero() {
			if ds, ok := orderMap["dateInsert"]; ok {
				if t, err := time.Parse(time.RFC3339, toString(ds)); err == nil {
					date = t
				}
			}
		}

		var ClientID int
		var ClientREGPhone sql.NullString
		ClientREGPhone = ExtractPhoneNumber(clientPhone)
		ClientExist, err := m.clientRepo.ExistByPhoneNumber(ClientREGPhone, clientPhone)
		if err != nil {
			return err
		}
		if ClientExist.ID == 0 {
			client, err := m.clientRepo.Create(&model.Client{
				Name:         clientName,
				Phone:        ClientREGPhone.String,
				Address:      "",
				Floor:        "",
				FlatNumber:   "",
				Entrance:     "",
				Active:       true,
				ClientTypeID: 1,
			})
			if err != nil {
				return err
			}
			ClientID = client.ID
		} else {
			ClientID = ClientExist.ID
		}

		var RecipientID int
		var RecipientREGPhone sql.NullString
		if recipientPhone != "" {
			RecipientREGPhone = ExtractPhoneNumber(recipientPhone)
			RecipientExist, err := m.clientRepo.ExistByPhoneNumber(RecipientREGPhone, recipientPhone)
			if err != nil {
				return err
			}
			if RecipientExist.ID == 0 {
				recipient, err := m.clientRepo.Create(&model.Client{
					Name:         recipientName,
					Phone:        RecipientREGPhone.String,
					Address:      address,
					Floor:        floor,
					FlatNumber:   flat,
					Entrance:     entrance,
					Active:       true,
					ClientTypeID: 1,
				})
				if err != nil {
					return err
				}
				RecipientID = recipient.ID
			} else {
				RecipientID = RecipientExist.ID
			}
		}

		var basketResp struct {
			BasketItems []map[string]any `json:"basketItems"`
		}
		_, err = m.bitrixCall("sale.basketitem.list", map[string]any{
			"filter": map[string]any{"ORDER_ID": orderID},
		}, &basketResp)
		if err != nil {
			return err
		}

		var orderBouquets []*model.OrderBouquet
		for _, bi := range basketResp.BasketItems {
			name := toString(bi["name"])
			qty := toInt(bi["quantity"])
			orderBouquets = append(orderBouquets, &model.OrderBouquet{Name: name, Count: qty})
		}

		priceStr := fmt.Sprintf("%.2f", toFloat64(o["price"]))
		priceDelivery := int(toFloat64(o["priceDelivery"]))
		if priceDelivery == 0 {
			priceDelivery = int(toFloat64(o["PRICE_DELIVERY"]))
		}
		sumPaid := int(toFloat64(o["sumPaid"]))

		orderModel := &model.Order{
			OrderSourceIDs:    pq.Int64Array{2},
			DeliveryTypeID:    0,
			OrderStatusID:     0,
			Cost:              &priceStr,
			PrePayment:        sumPaid,
			AlreadyPaid:       false,
			ClientID:          &ClientID,
			ClientName:        ptrToString(clientName),
			ClientPhone:       &ClientREGPhone.String,
			ClientTypeID:      ptrToInt(1),
			UserID:            userID,
			Bouquets:          orderBouquets,
			Comment:           comment,
			CreatedAt:         time.Now(),
			Date:              date,
			DeliveryTime:      deliveryTime,
			TimesOfDay:        model.TimesOfDayType(""),
			IsRecipientClient: false,
			RecipientID:       &RecipientID,
			DeliveryCost:      priceDelivery,
			Coordinates:       "",
			Address:           address,
			AddresseePhone:    RecipientREGPhone.String,
			AddresseeName:     recipientName,
			Entrance:          entrance,
			Flat:              flat,
			Floor:             floor,
			BitOrderID:        orderID,
			StoreID:           1,
		}

		status := toString(o["statusId"])
		if status == "" {
			status = toString(o["STATUS_ID"])
		}
		switch status {
		case config.SEND_TO_N, config.SEND_TO_P:
			orderModel.OrderStatusID = 1
		default:
			orderModel.OrderStatusID = 1
		}

		deliveryID := toInt(o["deliveryId"])
		if deliveryID == 0 {
			deliveryID = toInt(o["DELIVERY_ID"])
		}
		switch deliveryID {
		case config.B24_DELIVERY:
			orderModel.DeliveryTypeID = 2
		case 12:
			orderModel.DeliveryTypeID = 2
		case config.B24_PICKUP:
			orderModel.DeliveryTypeID = 1
		default:
			orderModel.DeliveryTypeID = 1
		}

		if _, err := m.orderRepo.Create(orderModel); err != nil {
			return errors.New("err create order")
		}
	}

	return nil
}

func (m *Manager) ProcessBitOrderCreate(userID int) error {
	// Get the latest bit_order_id from your own repository
	startID, err := m.orderRepo.LatestOrderID()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("not found")
		}
		return errors.New("error get order")
	}

	// Connect to the Bit24 table
	db, err := m.B24Connect()
	if err != nil {
		return err
	}
	defer db.Close()

	// Retrieve the latest available ID from the b_sale_order table
	var latestID int
	err = db.QueryRow("SELECT MAX(id) FROM b_sale_order").Scan(&latestID)
	if err != nil {
		return err
	}

	// Define your SQL query with the retrieved latest ID to get orders in the specified range

	query := `
		SELECT ID, PAYED, STATUS_ID, ALLOW_DELIVERY, PRICE_DELIVERY, PRICE, USER_ID, DATE_INSERT, SUM_PAID, DELIVERY_ID
		FROM b_sale_order 
		WHERE ID BETWEEN ? AND ? 
		AND NOT status_id = 'A' 
		AND IS_SYNC_B24 = 0
	`

	rows, err := db.Query(query, startID+1, latestID)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var BOrders []B24Order
	for rows.Next() {
		var BOrder B24Order
		err := rows.Scan(
			&BOrder.ID,
			&BOrder.Paid,
			&BOrder.StatusID,
			&BOrder.AllowDelivery,
			&BOrder.PriceDelivery,
			&BOrder.Price,
			&BOrder.UserID,
			&BOrder.DateInsert,
			&BOrder.SumPaid,
			&BOrder.DeliveryID,
		)
		if err != nil {
			return err
		}

		clientData, err := getClientData(db, BOrder.UserID, BOrder.ID) // get client data from b24
		var ClientID int
		var ClientREGPhone sql.NullString
		// REGPhone = ExtractPhoneNumber("+7 (123) 123-12-31") // push again
		ClientREGPhone = ExtractPhoneNumber(clientData.Phone.String)
		ClientExist, err := m.clientRepo.ExistByPhoneNumber(ClientREGPhone, clientData.Phone.String) //check existing client

		if err != nil {
			return err
		}

		if ClientExist.ID == 0 {
			if err != nil {
				log.Fatal(err)
			}
			var birthDay time.Time
			birthDay, _ = time.Parse(layoutISO, clientData.BirthDay.String)
			client, err := m.clientRepo.Create(&model.Client{
				Name:         clientData.Name.String + " " + clientData.LastName.String,
				Phone:        ClientREGPhone.String,
				Address:      "",
				Floor:        "",
				FlatNumber:   "",
				Entrance:     "",
				BirthDay:     birthDay,
				Active:       true,
				ClientTypeID: 1, //individual
			})
			if err != nil {
				return err
			}
			ClientID = client.ID
		} else {
			ClientID = ClientExist.ID
		}

		// get recipeint data
		recipeintData, err := getRecipientData(db, BOrder.ID)
		var RecipientID int
		var RecipientREGPhone sql.NullString

		if recipeintData.AddresseePhone.String != "" { // if recipient phone is exist, follow recipient logic
			RecipientREGPhone = ExtractPhoneNumber(recipeintData.AddresseePhone.String)
			RecipientExist, err := m.clientRepo.ExistByPhoneNumber(RecipientREGPhone, recipeintData.AddresseePhone.String) //check existing client

			if err != nil {
				return err
			}

			if RecipientExist.ID == 0 {
				if err != nil {
					return err
				}

				recipient, err := m.clientRepo.Create(&model.Client{
					Name:         recipeintData.AddresseeName.String,
					Phone:        RecipientREGPhone.String,
					Address:      recipeintData.Address.String,
					Floor:        recipeintData.Floor.String,
					FlatNumber:   recipeintData.Flat.String,
					Entrance:     recipeintData.Entrance.String,
					Active:       true,
					ClientTypeID: 1, //individual
				})
				if err != nil {
					return err
				}
				RecipientID = recipient.ID
			} else {
				RecipientID = RecipientExist.ID
			}
		}

		// get comment from b_sale_order_props_value
		comment, err := getComment(db, BOrder.ID)
		if err != nil {
			return err
		}

		orderBouquets, err := getOrderBouquets(db, BOrder.ID)
		if err != nil {
			return err
		}
		var date time.Time
		// date, _ = time.Parse(layoutISO, recipeintData.Date.String)

		// if recipeintData.Date.String == "" { // add crated_at when delivery date is empty
		// 	date, _ = time.Parse(layoutISO, BOrder.DateInsert)
		// }
		if recipeintData.Date.String != "" {
			date, _ = time.Parse(layoutISO, recipeintData.Date.String)
		} else {
			// Parse BOrder.DateInsert from string to time.Time
			date, _ = time.Parse(layoutDateTime, BOrder.DateInsert)
		}
		priceStr := fmt.Sprintf("%.2f", BOrder.Price)
		orderModel := &model.Order{
			OrderSourceIDs: pq.Int64Array{2},
			DeliveryTypeID: 0,
			OrderStatusID:  0,
			Cost:           &priceStr,
			PrePayment:     int(BOrder.SumPaid),
			// AlreadyPaid: func() bool {
			// 	if BOrder.Paid == "Y" {
			// 		return true
			// 	}
			// 	return false
			// }(),
			AlreadyPaid:  false, // always false from b24
			ClientID:     &ClientID,
			ClientName:   ptrToString(clientData.Name.String + " " + clientData.LastName.String),
			ClientPhone:  &ClientREGPhone.String,
			ClientTypeID: ptrToInt(1),
			UserID:       userID,
			Bouquets:     orderBouquets,
			Comment:      comment,
			CreatedAt:    time.Now(),
			Date:         date,
			DeliveryTime: recipeintData.Time.String,
			TimesOfDay:   model.TimesOfDayType(""),
			// Incognito:         false,
			IsRecipientClient: false,
			RecipientID:       &RecipientID,
			DeliveryCost:      int(BOrder.PriceDelivery),
			Coordinates:       "",
			Address:           recipeintData.Address.String,
			AddresseePhone:    RecipientREGPhone.String,
			AddresseeName:     recipeintData.AddresseeName.String,
			Entrance:          recipeintData.Entrance.String,
			Flat:              recipeintData.Flat.String,
			Floor:             recipeintData.Floor.String,
			BitOrderID:        BOrder.ID,
			StoreID:           1,
		}

		// Set NULL for fields with no date value
		if orderModel.CreatedAt.IsZero() {
			orderModel.CreatedAt = time.Time{}
		}
		if orderModel.Date.IsZero() {
			orderModel.Date = time.Time{}
		}

		// set order status
		switch BOrder.StatusID {
		case config.SEND_TO_N:
			orderModel.OrderStatusID = 1
		case config.SEND_TO_P:
			orderModel.OrderStatusID = 1
		default:
			orderModel.OrderStatusID = 1
		}

		//set delivery type
		switch BOrder.DeliveryID {
		case config.B24_DELIVERY:
			orderModel.DeliveryTypeID = 2
		case 12:
			orderModel.DeliveryTypeID = 2
		case config.B24_PICKUP:
			orderModel.DeliveryTypeID = 1
		default:
			orderModel.DeliveryTypeID = 1
		}

		_, errCreateOrder := m.orderRepo.Create(orderModel)
		if errCreateOrder != nil {
			return errors.New("err create order")
		}

		//update order status
		updateStatusErr := updateBitOrderStatus(db, BOrder.ID, 0)
		if updateStatusErr != nil {
			return updateStatusErr
		}

		// Append the order to the slice
		BOrders = append(BOrders, BOrder)
	}

	// Log the result
	log.Printf("Processed orders: %+v", BOrders)
	return nil

}

// func (m *Manager) BitOrderCreate() httprouter.Handle {

// }
func updateBitOrderStatus(db *sql.DB, ID int, StatusID int) error {
	// Define a SQL query to update the order status for the user.
	query := "UPDATE b_sale_order SET IS_SYNC_B24=1, STATUS_ID = ? WHERE ID = ?"
	var newStatusValue string

	// Check if StatusID is 2, 3, or 7; if so, do not proceed with the update.
	if StatusID == 2 || StatusID == 3 || StatusID == 7 {
		return nil // or return an error if you want to indicate that no update was made
	}

	if StatusID != 0 {
		switch StatusID {
		case 1:
			newStatusValue = config.SEND_TO_FS_F
		case 4:
			newStatusValue = config.B24_DELIVERED
		case 5:
			newStatusValue = config.B24_CANCELED
		case 6:
			newStatusValue = config.B24_COMPLETED
		default:
			newStatusValue = config.SEND_TO_FS_F
		}
	} else {
		newStatusValue = config.SEND_TO_FS
	}

	// Execute the SQL query to update the order status.
	_, err := db.Exec(query, newStatusValue, ID)
	if err != nil {
		return err
	}
	return nil
}

func getClientData(db *sql.DB, userID int, orderID int) (*Client, error) {
	query := "SELECT NAME, LAST_NAME, ACTIVE, PERSONAL_BIRTHDATE, DATE_REGISTER FROM b_user WHERE id = ?"

	// Execute the query
	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clientData Client

	// Iterate through the query results
	for rows.Next() {
		err := rows.Scan(
			&clientData.Name,
			&clientData.LastName,
			&clientData.Active,
			&clientData.BirthDay,
			&clientData.RegisterDate,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	phoneQuery := "SELECT VALUE FROM b_sale_order_props_value WHERE order_id = ? AND CODE = 'PHONE'"
	var phone sql.NullString

	err = db.QueryRow(phoneQuery, orderID).Scan(&phone)
	if err != nil {
		if err == sql.ErrNoRows {
			clientData.Phone = sql.NullString{String: "", Valid: false}
		} else {
			return nil, err
		}
	} else {
		clientData.Phone = phone
	}

	return &clientData, nil
}

func getRecipientData(db *sql.DB, orderID int) (*Recipient, error) {
	query := "SELECT NAME, VALUE, CODE FROM b_sale_order_props_value WHERE ORDER_ID = ?"

	// Execute the query
	rows, err := db.Query(query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recipientData Recipient

	// Iterate through the query results
	for rows.Next() {
		var name, code string
		var value sql.NullString
		err := rows.Scan(&name, &value, &code)
		if err != nil {
			return nil, err
		}

		// Check if value is empty or NULL
		if !value.Valid || value.String == "" {
			switch code {
			case "RECIPIENT_NAME":
				recipientData.AddresseeName = sql.NullString{String: "", Valid: false}
			case "dostPHONE":
				recipientData.AddresseePhone = sql.NullString{String: "", Valid: false}
			case "ADDRESS":
				recipientData.Address = sql.NullString{String: "", Valid: false}
			case "ENTRANCE":
				recipientData.Entrance = sql.NullString{String: "", Valid: false}
			case "FLAT":
				recipientData.Flat = sql.NullString{String: "", Valid: false}
			case "FLOOR":
				recipientData.Floor = sql.NullString{String: "", Valid: false}
			case "TIME":
				recipientData.Time = sql.NullString{String: "", Valid: false}
			case "DATE":
				recipientData.Date = sql.NullString{String: "", Valid: false}
			}
		} else {
			// Assuming the CODE field determines the type of value
			switch code {
			case "RECIPIENT_NAME":
				recipientData.AddresseeName = sql.NullString{String: value.String, Valid: true}
			case "dostPHONE":
				recipientData.AddresseePhone = sql.NullString{String: value.String, Valid: true}
			case "ADDRESS":
				recipientData.Address = sql.NullString{String: value.String, Valid: true}
			case "ENTRANCE":
				recipientData.Entrance = sql.NullString{String: value.String, Valid: true}
			case "FLAT":
				recipientData.Flat = sql.NullString{String: value.String, Valid: true}
			case "FLOOR":
				recipientData.Floor = sql.NullString{String: value.String, Valid: true}
			case "TIME":
				recipientData.Time = sql.NullString{String: value.String, Valid: true}
			case "DATE":
				date, err := time.Parse(layoutDMY, value.String)
				if err != nil {
					return nil, err
				}
				recipientData.Date = sql.NullString{String: date.Format(layoutISO), Valid: true}
			}
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &recipientData, nil
}

func getComment(db *sql.DB, orderID int) (string, error) {
	query := "SELECT NAME, VALUE, CODE FROM b_sale_order_props_value WHERE ORDER_ID = ?"
	// Execute the query
	rows, err := db.Query(query, orderID)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var comment string
	// Iterate through the result set
	for rows.Next() {
		var name, value, code sql.NullString
		if err := rows.Scan(&name, &value, &code); err != nil {
			return "", err
		}
		// Check if the value is NULL or empty before processing
		if !value.Valid || value.String == "" {
			continue // Skip NULL or empty values
		}
		// Use switch statement for the code check
		switch code.String {
		case "WISHES", "POSTCARD_TEXT":
			if comment != "" {
				comment += " "
			}
			comment += name.String + ": " + value.String
		}
	}
	// Check for errors from iterating over rows
	if err := rows.Err(); err != nil {
		return "", err
	}
	return comment, nil
}

func getOrderBouquets(db *sql.DB, orderID int) ([]*model.OrderBouquet, error) {
	query := "SELECT QUANTITY, NAME FROM b_sale_basket WHERE order_id = ?"

	rows, err := db.Query(query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orderBouquets []*model.OrderBouquet

	for rows.Next() {
		var quantity int
		var name string
		err := rows.Scan(&quantity, &name)
		if err != nil {
			return nil, err
		}

		orderBouquet := &model.OrderBouquet{
			Name:  name,
			Count: quantity,
		}
		orderBouquets = append(orderBouquets, orderBouquet)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orderBouquets, nil
}

func ExtractPhoneNumber(input string) sql.NullString {
	// Compile the regular expression to find all digits
	re := regexp.MustCompile("[0-9]+")
	// Find all matches in the input string
	matches := re.FindAllString(input, -1)
	// If matches are found, use the first match
	if len(matches) > 0 {
		// Join all matches to form a complete phone number
		phoneNumber := strings.Join(matches, "")
		// Check if the phone number starts with '7' and replace it with '8'
		if strings.HasPrefix(phoneNumber, "7") {
			phoneNumber = "8" + phoneNumber[1:] // Replace '7' with '8'
		}
		return sql.NullString{
			String: phoneNumber,
			Valid:  true,
		}
	}
	// If no match is found, return an invalid sql.NullString
	return sql.NullString{}
}

func ptrToString(s string) *string {
	return &s
}

func ptrToInt(i int) *int {
	return &i
}
