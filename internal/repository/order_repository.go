package repository

import (
	"strconv"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const orderTName = "orders"
const orderBouquetsTName = "order_bouquets"
const orderGoodsTName = "order_goods"
const orderStatusTName = "order_statuses"
const orderSourceTName = "order_sources"
const orderDeliveryTypeTName = "delivery_types"

type OrderRepository struct {
	db *gorm.DB
}

type OrderListFilter struct {
	Limit          int
	Page           int
	OrderStatusID  int
	OrderStatusIDs []int
	ClientID       int
	UserID         int
	TimesOfDayType model.TimesOfDayType
	StartDate      time.Time
	EndDate        time.Time
	OrderIDs       []int
	DelveryTypeID  int
	StoreID        int
	CourierID      int
	OrderID        int
	SearchOrderID  int
}

type OrderByCriteria struct {
	Field string `json:"field"`
	Type  string `json:"type"`
}

func NewOrderRepo(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (or *OrderRepository) Create(order *model.Order) (*model.Order, error) {
	db := or.db.Table(orderTName).Create(order)
	if db.Error != nil {
		return nil, db.Error
	}

	return order, nil
}

func (or *OrderRepository) List(filter *OrderListFilter, orderBy []OrderByCriteria) ([]*model.Order, error) {
	db := or.db.Table(orderTName).
		Preload("User").
		Preload("Client").
		Preload("Recipient").
		Preload("Courier").
		Preload("Bouquets").
		Preload("Bouquets.OrderGoods").
		Preload("Bouquets.OrderGoods.Good").
		Preload("Bouquets.OrderGoods.SyncedBouquet").
		Preload("OrderGoods").
		Preload("OrderGoods.Good").
		Preload("OrderGoods.SyncedBouquet").
		Preload("OrderStatus").
		Preload("BankPayment")

	db.Limit(filter.Limit)
	offset := (filter.Limit * filter.Page) - filter.Limit

	if filter.Page > 1 && offset >= 0 {
		db.Offset(offset)
	}

	if filter.OrderStatusID != 0 {
		db.Where("order_status_id = ?", filter.OrderStatusID)
	}

	if filter.ClientID != 0 {
		db.Where("orders.client_id = ?", filter.ClientID)
		// Where("status = ? OR status = ?", model.AdditionalOrderOrderStatus, model.CompletedOrderStatus)
	}

	if filter.UserID != 0 {
		db.Where("user_id = ?", filter.UserID)
	}

	if filter.CourierID != 0 {
		db.Where("orders.courier_id = ?", filter.CourierID)
		// push again
	}

	if filter.TimesOfDayType != "" {
		db.Where("times_of_day = ?", filter.TimesOfDayType)
	}

	if !filter.StartDate.IsZero() {
		db.Where("date >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		endDatePlusOne := filter.EndDate.AddDate(0, 0, 1)
		db = db.Where("date < ?", endDatePlusOne)
	}

	if filter.DelveryTypeID != 0 {
		db.Where("delivery_type_id = ?", filter.DelveryTypeID)
	}
	if filter.StoreID != 0 {
		db.Where("orders.store_id = ?", filter.StoreID)
	}
	if filter.SearchOrderID != 0 {
		db = db.Where(
			"CAST(orders.id AS TEXT) LIKE ?",
			"%"+strconv.Itoa(filter.SearchOrderID)+"%",
		)
	}
	if filter.OrderID != 0 {
		db.Where("orders.id = ?", filter.OrderID)
	}
	
	if len(filter.OrderStatusIDs) > 0 {
		containsAll := false
		for _, id := range filter.OrderStatusIDs {
			if id == 0 {
				containsAll = true
				break
			}
		}
		if !containsAll {
			db = db.Where("order_status_id IN (?)", filter.OrderStatusIDs)
		}
	}

	if len(filter.OrderIDs) > 0 {
		containsAll := false
		for _, id := range filter.OrderIDs {
			if id == 0 {
				containsAll = true
				break
			}
		}
		if !containsAll {
			db = db.Where("orders.id IN (?)", filter.OrderIDs)
		}
	}

	joinMap := map[string]string{
		"client":       "LEFT JOIN clients ON orders.client_id = clients.id",
		"courier":      "LEFT JOIN users ON orders.courier_id = users.id",
		"bouquets":     "LEFT JOIN bouquets ON orders.id = bouquets.order_id",
		"user":         "LEFT JOIN users ON orders.user_id = users.id",
		"order_status": "LEFT JOIN order_statuses ON orders.order_status_id = order_statuses.id",
	}

	if len(orderBy) > 0 {
		for _, criteria := range orderBy {
			parts := strings.Split(criteria.Field, ".")
			if len(parts) == 1 {
				// Single field
				if parts[0] == "bouquets" {
					db = db.Joins(joinMap["bouquets"]).
						Group("orders.id").
						Select("orders.*, array_agg(bouquets.*) AS bouquets")
					if criteria.Type == "desc_nulls_last" {
						db = db.Order("MAX(bouquets.id) DESC NULLS LAST")
					} else if criteria.Type == "asc_nulls_last" {
						db = db.Order("MAX(bouquets.id) ASC NULLS LAST")
					}
				} else {
					if criteria.Type == "desc_nulls_last" {
						db = db.Order(parts[0] + " DESC NULLS LAST")
					} else if criteria.Type == "asc_nulls_last" {
						db = db.Order(parts[0] + " ASC NULLS LAST")
					}
				}
			} else if len(parts) == 2 {
				// Relationship field
				switch parts[0] {
				case "client":
					if criteria.Type == "desc_nulls_last" {
						db = db.Joins(joinMap["client"]).
							Order("clients." + parts[1] + " DESC NULLS LAST")
					} else if criteria.Type == "asc_nulls_last" {
						db = db.Joins(joinMap["client"]).
							Order("clients." + parts[1] + " ASC NULLS LAST")
					}
				case "user":
					if criteria.Type == "desc_nulls_last" {
						db = db.Joins(joinMap["user"]).
							Order("users." + parts[1] + " DESC NULLS LAST")
					} else if criteria.Type == "asc_nulls_last" {
						db = db.Joins(joinMap["user"]).
							Order("users." + parts[1] + " ASC NULLS LAST")
					}
				case "courier":
					if criteria.Type == "desc_nulls_last" {
						db = db.Joins(joinMap["courier"]).
							Order("users." + parts[1] + " DESC NULLS LAST")
					} else if criteria.Type == "asc_nulls_last" {
						db = db.Joins(joinMap["courier"]).
							Order("users." + parts[1] + " ASC NULLS LAST")
					}
				case "order_status":
					if criteria.Type == "desc_nulls_last" {
						db = db.Joins(joinMap["order_status"]).
							Order("order_statuses." + parts[1] + " DESC NULLS LAST")
					} else if criteria.Type == "asc_nulls_last" {
						db = db.Joins(joinMap["order_status"]).
							Order("order_statuses." + parts[1] + " ASC NULLS LAST")
					}
				}
			}
		}
	} else {
		db = db.Order("id desc")
	}
	// if len(orderBy) > 0 {
	// 	for _, criteria := range orderBy {
	// 		switch criteria.Type {
	// 		case "asc_nulls_last":
	// 			db = db.Order(criteria.Field + " ASC NULLS LAST")
	// 		case "desc_nulls_last":
	// 			db = db.Order(criteria.Field + " DESC NULLS LAST")
	// 		default:
	// 			db = db.Order(criteria.Field + " DESC")
	// 		}
	// 	}
	// } else {
	// 	db = db.Order("id desc")
	// }

	var orders []*model.Order
	if len(filter.OrderIDs) != 0 {
		db = db.Find(&orders, filter.OrderIDs)
	} else {
		db = db.Find(&orders)
	}

	if db.Error != nil {
		return nil, db.Error
	}

	return orders, nil
}

func (or *OrderRepository) Count(filter *OrderListFilter) (int, error) {
	db := or.db.Table(orderTName).
		Order("created_at desc")

	if filter.OrderStatusID != 0 {
		db.Where("order_status_id = ?", filter.OrderStatusID)
	}

	if filter.ClientID != 0 {
		db.Where("client_id = ?", filter.ClientID)
		// Where("status = ? OR status = ?", model.AdditionalOrderOrderStatus, model.CompletedOrderStatus)
	}

	if filter.UserID != 0 {
		db.Where("user_id = ?", filter.UserID)
	}

	if filter.TimesOfDayType != "" {
		db.Where("times_of_day = ?", filter.TimesOfDayType)
	}

	if !filter.StartDate.IsZero() {
		db.Where("date >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		db.Where("date <= ?", filter.EndDate)
	}

	if filter.DelveryTypeID != 0 {
		db.Where("delivery_type_id = ?", filter.DelveryTypeID)
	}

	var count int64
	db = db.Count(&count)

	if db.Error != nil {
		return 0, db.Error
	}

	return int(count), nil
}

func (or *OrderRepository) GetByID(id int) (*model.Order, error) {
	order := &model.Order{}
	db := or.db.Table(orderTName).
		Preload("Bouquets").
		Preload("Bouquets.OrderGoods").
		Preload("Bouquets.OrderGoods.Good").
		Preload("Bouquets.OrderGoods.SyncedBouquet").
		Preload("OrderStatus").
		Preload("Client").
		Preload("Recipient").
		Preload("Courier").
		Preload("User").
		Where("id = ?", id).
		First(order)

	if db.Error != nil {
		return nil, db.Error
	}

	return order, nil
}

func (or *OrderRepository) OrderGoodsByOrderID(OrderId int) ([]*model.OrderGoods, error) {
	var orderGoods []*model.OrderGoods
	db := or.db.Table(orderGoodsTName).
		Where("order_id = ?", OrderId).
		Find(&orderGoods)

	if db.Error != nil {
		return nil, db.Error
	}

	return orderGoods, nil
}

func (or *OrderRepository) CreateOrderGoods(orderGoods *model.OrderGoods) (*model.OrderGoods, error) {
	db := or.db.Table(orderGoodsTName).Create(orderGoods)
	if db.Error != nil {
		return nil, db.Error
	}

	return orderGoods, nil
}

func (or *OrderRepository) CreateOrderBouquet(orderBouquet *model.OrderBouquet) (*model.OrderBouquet, error) {
	log.Debugf("Creating order bouquet: %+v", orderBouquet)
	db := or.db.Table(orderBouquetsTName).Create(orderBouquet)
	if db.Error != nil {
		log.Errorf("Error creating order bouquet: %v", db.Error)
		return nil, db.Error
	}
	log.Debugf("Created order bouquet with ID: %d", orderBouquet.ID)
	return orderBouquet, nil
}

func (or *OrderRepository) Update(order *model.Order, deleteBouquets bool) error {
	if err := or.db.Transaction(func(tx *gorm.DB) error {
		if deleteBouquets {
			// Delete existing order bouquets
			if err := tx.Table(orderBouquetsTName).
				Where("order_id = ?", order.ID).
				Delete(&model.OrderBouquet{}).Error; err != nil {
				return err
			}

			// Delete existing order goods
			if err := tx.Table(orderGoodsTName).
				Where("order_id = ?", order.ID).
				Delete(&model.OrderGoods{}).Error; err != nil {
				return err
			}
		}

		// Update the main order (excluding associations)
		if err := tx.Table(orderTName).Omit("Client", "Bouquets", "OrderGoods").Save(order).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

func (or *OrderRepository) UpdateIsPrintedStatus(orderIDs []int) ([]*model.Order, error) {
	var orders []*model.Order

	// Update is_printed status for retrieved orders
	if err := or.db.Table(orderTName).Where("id IN (?)", orderIDs).Update("is_printed", true).Error; err != nil {
		return nil, err
	}

	// Retrieve orders by IDs
	if err := or.db.Table(orderTName).
		Preload("User").
		Preload("Client").
		Preload("Recipient").
		Preload("Courier").
		Preload("Bouquets").
		Preload("OrderStatus").
		Where("id IN (?)", orderIDs).
		Find(&orders).Error; err != nil {
		return nil, err
	}

	return orders, nil
}

func (or *OrderRepository) LatestOrderID() (id int, err error) {
	order := &model.Order{}
	db := or.db.Table(orderTName).
		Where("bit_order_id IS NOT NULL").
		Order("bit_order_id DESC").
		First(order)

	if db.Error != nil {
		return 0, db.Error // Return the error to the caller
	}

	return order.BitOrderID, nil // Return the latest order ID and no error
}

func (or *OrderRepository) OrderClientGet(clientID int) ([]*model.Order, error) {
	db := or.db.Table(orderTName).
		// Preload("User").
		// Preload("Client").
		// Preload("Recipient").
		Preload("Bouquets").Order("created_at desc")

	var orders []*model.Order
	db.Where("client_id = ? AND order_status_id != ?", clientID, 2).
		Find(&orders)

	if db.Error != nil {
		return nil, db.Error
	}

	return orders, nil
}
func (or *OrderRepository) OrderGoodsGetByID(ID int) (*model.OrderGoods, error) {
	orderGoods := &model.OrderGoods{}
	db := or.db.Table(orderGoodsTName).
		Where("id = ?", ID).
		First(&orderGoods)

	if db.Error != nil {
		return nil, db.Error
	}

	return orderGoods, nil
}

func (or *OrderRepository) UpdateOrderGoods(orderGoods *model.OrderGoods) error {
	db := or.db.Table(orderGoodsTName).Save(orderGoods)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (or *OrderRepository) UpdateOrderBouquet(bouquetID int) error {
	db := or.db.Table(orderBouquetsTName).
		Where("id = ?", bouquetID).
		Update("done", true)

	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (or *OrderRepository) UpdateOrderGood(bouquetID int) (*model.OrderGoods, error) {
	orderGood := &model.OrderGoods{}
	// First, update `done` field
	if err := or.db.
		Table(orderGoodsTName).
		Where("id = ?", bouquetID).
		Update("done", true).Error; err != nil {
		return nil, err
	}

	// Then fetch the updated record to access GoodID or SyncedBouquetID
	if err := or.db.
		Table(orderGoodsTName).
		Preload("Good").
		Where("id = ?", bouquetID).
		First(&orderGood).Error; err != nil {
		return nil, err
	}

	return orderGood, nil
}

func (or *OrderRepository) UpdateOrderAlreadyPaid(orderID int) error {
	db := or.db.Table(orderTName).
		Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"already_paid":    true,
			"payment_type_id": 17, //bank payment
		})
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (or *OrderRepository) UpdateOrderBit24(ID int, bit24ID int) error {
	db := or.db.Table(orderTName).
		Where("id = ?", ID).
		Update("bit_order_id", bit24ID)

	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (or *OrderRepository) UpdateOrderAmount(ID int, Amount string) error {
	db := or.db.Table(orderTName).
		Where("id = ?", ID).
		Update("cost", Amount)

	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (or *OrderRepository) OrderStatusList() ([]*model.OrderStatus, error) {
	db := or.db.Table(orderStatusTName).
		Order("id asc")
	var orderStatus []*model.OrderStatus
	db = db.Find(&orderStatus)
	if db.Error != nil {
		return nil, db.Error
	}

	return orderStatus, nil
}

func (or *OrderRepository) GetOrderStatusByID(id int) (*model.OrderStatus, error) {
	orderStatus := &model.OrderStatus{}
	db := or.db.Table(orderStatusTName).
		Where("id = ?", id).
		First(orderStatus)

	if db.Error != nil {
		return nil, db.Error
	}

	return orderStatus, nil
}

func (or *OrderRepository) ChanngeOrderStatus(orderID, orderStatusID int, deliveryComment *string, courierID *int) (*model.Order, error) {
	db := or.db
	if err := db.Model(&model.Order{}).
		Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"order_status_id":  orderStatusID,
			"delivery_comment": deliveryComment,
			"courier_id":       courierID,
		}).Error; err != nil {
		return nil, err
	}
	// Fetch the updated order
	updatedOrder, err := or.GetByID(orderID)
	if err != nil {
		return nil, err
	}

	return updatedOrder, nil
}

func (or *OrderRepository) MultiChanngeOrderStatus(orderID, orderStatusID int, courierID *int) (*model.Order, error) {
	db := or.db
	if err := db.Model(&model.Order{}).
		Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"order_status_id": orderStatusID,
			"courier_id":      courierID,
		}).Error; err != nil {
		return nil, err
	}
	// Fetch the updated order
	updatedOrder, err := or.GetByID(orderID)
	if err != nil {
		return nil, err
	}

	return updatedOrder, nil
}

func (or *OrderRepository) ChanngeOrderComment(orderID int, orderComment string) (*model.Order, error) {
	db := or.db
	if err := db.Model(&model.Order{}).
		Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"comment": orderComment,
		}).Error; err != nil {
		return nil, err
	}
	// Fetch the updated order
	updatedOrder, err := or.GetByID(orderID)
	if err != nil {
		return nil, err
	}
	return updatedOrder, nil
}
func (or *OrderRepository) OrderSourceList() ([]*model.OrderSource, error) {
	db := or.db.Table(orderSourceTName).
		Order("id asc")
	var orderSource []*model.OrderSource
	db = db.Find(&orderSource)
	if db.Error != nil {
		return nil, db.Error
	}

	return orderSource, nil
}

func (or *OrderRepository) OrderDeliveryTypeList() ([]*model.OrderDeliveryType, error) {
	db := or.db.Table(orderDeliveryTypeTName).
		Order("id asc")
	var orderSource []*model.OrderDeliveryType
	db = db.Find(&orderSource)
	if db.Error != nil {
		return nil, db.Error
	}

	return orderSource, nil
}

func (or *OrderRepository) UpdateBitOrderID() error {
	db := or.db.Table(orderTName).
		Where("bit_order_id IS NOT NULL AND bit_order_id != ?", 0).
		Update("bit_order_id", 0)

	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (or *OrderRepository) UpdateBit24ID(bit24ID int) error {
	var latestOrderID int
	// Retrieve the latestOrderID from the database
	err := or.db.Table(orderTName).
		Order("id DESC").
		Limit(1).
		Select("id").
		Scan(&latestOrderID).Error

	if err != nil {
		return err
	}

	// Update the bit_order_id field using the fetched latestOrderID
	err = or.db.Table(orderTName).
		Where("id = ?", latestOrderID).
		Update("bit_order_id", bit24ID).Error

	if err != nil {
		return err
	}

	return nil
}

func (or *OrderRepository) DeleteOrderBouquetsByOrderID(orderID int) error {
	return or.db.Table(orderBouquetsTName).Where("order_id = ?", orderID).Delete(&model.OrderBouquet{}).Error
}

func (or *OrderRepository) DeleteOrderGoodsByOrderID(orderID int) error {
	return or.db.Table(orderGoodsTName).Where("order_id = ?", orderID).Delete(&model.OrderGoods{}).Error
}

// UpdateClientInfoInOrders updates client_name and client_phone in orders where client_id matches
func (or *OrderRepository) UpdateClientInfoInOrders(clientID int, clientName, clientPhone string) error {
	db := or.db.Table(orderTName).
		Where("client_id = ?", clientID).
		Updates(map[string]interface{}{
			"client_name":  clientName,
			"client_phone": clientPhone,
		})

	if db.Error != nil {
		return db.Error
	}

	return nil
}

// UpdateRecipientInfoInOrders updates addressee_name and addressee_phone in orders where recipient_id matches
func (or *OrderRepository) UpdateRecipientInfoInOrders(recipientID int, addresseeName, addresseePhone string) error {
	db := or.db.Table(orderTName).
		Where("recipient_id = ?", recipientID).
		Updates(map[string]interface{}{
			"addressee_name":  addresseeName,
			"addressee_phone": addresseePhone,
		})

	if db.Error != nil {
		return db.Error
	}

	return nil
}