package bootstrap

import (
	"net/http"

	"gitlab.com/mgpapikyan/fsongo/internal/app"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
	"gitlab.com/mgpapikyan/fsongo/internal/middleware"

	"github.com/julienschmidt/httprouter"
)

func InitRouter(cfg *config.Config, router *httprouter.Router, manager *app.Manager) {
	mwManager := middleware.New(cfg)

	router.GET("/swagger/*any", manager.Swagger())

	router.POST("/auth", manager.GetToken())

	router.POST("/users", mwManager.Use(manager.UserCreate()))
	router.POST("/users/:id", mwManager.Use(manager.UserUpdate()))
	router.GET("/users", mwManager.Use(manager.UserList()))
	router.GET("/user-list", mwManager.Use(manager.UserGet()))
	router.GET("/users/:id", mwManager.Use(manager.UserGetByID()))

	router.POST("/groups", mwManager.Use(manager.GroupCreate()))
	router.GET("/groups", mwManager.Use(manager.GroupList()))
	router.POST("/groups/:id", mwManager.Use(manager.GroupUpdate()))

	router.POST("/goods", mwManager.Use(manager.GoodCreate()))
	router.GET("/goods", mwManager.Use(manager.GoodList()))
	router.GET("/goods/:id", mwManager.Use(manager.GoodGet()))
	router.POST("/goods/:id", mwManager.Use(manager.GoodUpdate()))
	router.POST("/goods-sort/:id", mwManager.Use(manager.GoodSortUpdate()))
	router.GET("/goods-bouquet-search", mwManager.Use(manager.GoodsBouquetSearch()))

	router.GET("/clients", mwManager.Use(manager.ClientList()))
	router.GET("/clients/:id", mwManager.Use(manager.ClientGet()))
	router.POST("/clients", mwManager.Use(manager.ClientCreate()))
	router.POST("/clients/:id", mwManager.Use(manager.ClientUpdate()))
	router.DELETE("/clients/:id", mwManager.Use(manager.ClientDelete()))
	router.GET("/client-types", mwManager.Use(manager.ClientType()))
	router.POST("/client-delete/:id", mwManager.Use(manager.UpdateClientByID()))

	router.GET("/purchases", mwManager.Use(manager.PurchaseList()))
	router.GET("/purchases/:id", mwManager.Use(manager.PurchaseGet()))
	router.POST("/purchases", mwManager.Use(manager.PurchaseCreate()))
	router.POST("/purchases-sync", mwManager.Use(manager.PurchaseSyncCreate()))
	router.GET("/purchase-types", mwManager.Use(manager.PurchaseType()))

	router.GET("/pages", mwManager.Use(manager.PageList()))
	router.POST("/pages", mwManager.Use(manager.PageCreate()))
	router.GET("/pages/:id", mwManager.Use(manager.PageGet()))
	router.POST("/pages/:id", mwManager.Use(manager.PageUpdate()))
	// router.GET("/pages/:id", mwManager.Use(manager.PurchaseGet()))

	router.GET("/orders", mwManager.Use(manager.OrderList()))
	router.POST("/orders-print", mwManager.Use(manager.OrderIsPrinted()))
	router.GET("/orders/:id", mwManager.Use(manager.OrderGet()))
	router.POST("/orders/:id", mwManager.Use(manager.OrderUpdate()))
	router.POST("/orders", mwManager.Use(manager.OrderCreate()))
	router.GET("/orders-status", mwManager.Use(manager.OrderStatus()))
	router.POST("/orders-status", mwManager.Use(manager.UpdateOrderStatus()))
	router.POST("/multi-orders-status", mwManager.Use(manager.MultiUpdateOrderStatus()))
	router.GET("/orders-source", mwManager.Use(manager.OrderSource()))
	router.GET("/orders-delivery-types", mwManager.Use(manager.OrderDeliveryType()))
	router.GET("/orders-count", mwManager.Use(manager.OrderCount()))
	router.POST("/orders-comment", mwManager.Use(manager.UpdateOrderComment()))

	router.GET("/history", mwManager.Use(manager.HistoryGet()))
	router.GET("/change-client-bouquet", mwManager.Use(manager.ChangeClientofBouquet()))

	router.POST("/bouquet-payment", mwManager.Use(manager.BouquetPaymentCreate()))
	router.POST("/bouquet-multi-payment", mwManager.Use(manager.BouquetMultiPaymentCreate()))

	router.GET("/bouquets", mwManager.Use(manager.BouquetList()))
	router.GET("/bouquets/:id", mwManager.Use(manager.BouquetGet()))
	router.POST("/bouquets/:id/revert", mwManager.Use(manager.BouquetRevert()))
	router.POST("/bouquets-multi-revert", mwManager.Use(manager.BouquetMultiRevert()))
	router.POST("/bouquets/:id/move", mwManager.Use(manager.BouquetMove()))
	router.POST("/bouquets-multi-print", manager.BouquetMultiPrint())
	router.GET("/bouquets-order-client", mwManager.Use(manager.BouquetOrderClientGet()))
	router.POST("/bouquets-sync/:id", mwManager.Use(manager.BouquetSync()))
	router.POST("/bouquets-manual-sync", mwManager.Use(manager.BouquetManualSync()))

	router.GET("/payments", mwManager.Use(manager.PaymentList()))
	router.POST("/payments", mwManager.Use(manager.UpdateClientPayment()))
	router.POST("/multi-payments", mwManager.Use(manager.MultiUpdateClientPayment()))
	router.POST("/payments-vendor", manager.PaymentVendor())
	router.GET("/payments-vendor/:bouquet_id", mwManager.Use(manager.GetPaymentVendor()))
	router.POST("/payments-vendo-history", mwManager.Use(manager.GetVendoTekHistory()))
	router.POST("/payments-vendo-cancel", mwManager.Use(manager.CancelBouquetPayment()))
	router.POST("/payments-bank", mwManager.Use(manager.PaymentBank()))
	router.POST("/payments-qr-bank", mwManager.Use(manager.PaymentQrBank()))
	router.POST("/payments-bank-status", mwManager.Use(manager.PaymentBankStatus()))
	router.POST("/payments-get-bank-status", mwManager.Use(manager.GetBankStatus()))
	router.GET("/payments-close-day", mwManager.Use(manager.PaymentCloseDay()))

	router.GET("/bill-history", mwManager.Use(manager.BillHistoryList()))

	router.GET("/zones", mwManager.Use(manager.ZonesGet()))

	router.GET("/payment-types", mwManager.Use(manager.PaymentTypesList()))
	router.GET("/payment-types/:client_id", mwManager.Use(manager.PaymentTypesByClientId()))
	router.POST("/payment-types/:id", mwManager.Use(manager.PaymentTypesUpdate()))
	router.POST("/payment-types", mwManager.Use(manager.PaymentTypesCreate()))
	router.DELETE("/payment-types/:id", mwManager.Use(manager.PaymentTypesDelete()))
	router.POST("/payment-types-sort", mwManager.Use(manager.PaymentTypesSortUpdate()))

	router.GET("/courier", mwManager.Use(manager.CourierList()))

	router.POST("/bit-order-create", mwManager.Use(manager.BitOrderCreate()))
	router.POST("/bitrix-full-sync", mwManager.Use(manager.BitrixFullSync()))
	router.GET("/bit-category", mwManager.Use(manager.BitCategory()))
	router.GET("/bit-category-list", mwManager.Use(manager.BitCategoryList()))
	router.GET("/bit-bouquet", mwManager.Use(manager.BitBouquetList()))
	router.GET("/bit-bouquet/:id", mwManager.Use(manager.BitBouquetGet()))

	router.GET("/setting-remote", mwManager.Use(manager.GetSettingRemoteList()))
	router.POST("/setting-remote", mwManager.Use(manager.SettingRemoteCreate()))
	router.POST("/setting-remote/:id", mwManager.Use(manager.SettingRemoteUpdate()))
	router.GET("/setting-remote/:id", manager.GetSettingRemote())
	router.GET("/bit-order-reset", mwManager.Use(manager.SettingRemoteRest()))

	router.GET("/field-mapping", mwManager.Use(manager.GetFieldMappingList()))
	router.POST("/field-mapping", mwManager.Use(manager.FieldMappingCreate()))
	router.GET("/field-mapping/:id", mwManager.Use(manager.GetFieldMapping()))
	router.POST("/field-mapping/:id", mwManager.Use(manager.FieldMappingUpdate()))
	router.GET("/field-mapping-orders", mwManager.Use(manager.GetOrderField()))
	router.GET("/field-mapping-b24", mwManager.Use(manager.GetB24Field()))
	// remove authtoken
	router.GET("/store", manager.StoreList())
	router.POST("/store", mwManager.Use(manager.StoreCreate()))
	router.POST("/store/:id", mwManager.Use(manager.StoreUpdate()))

	router.GET("/zont", mwManager.Use(manager.GetZontData()))

	router.GET("/reports", mwManager.Use(manager.ReportsGoodCalc()))
	router.GET("/reports-goods", mwManager.Use(manager.ReportsGoods()))
	router.GET("/report-types", mwManager.Use(manager.ReportTypeList()))
	router.GET("/report-day-financial", mwManager.Use(manager.ReportFinancialDay()))
	router.POST("/report-day-financial", mwManager.Use(manager.ReportFinancialDayCreate()))
	router.GET("/report-month-financial", mwManager.Use(manager.ReportFinancialMonth()))

	router.GET("/salary", mwManager.Use(manager.SalaryList()))
	router.POST("/salary", mwManager.Use(manager.SalaryCreate()))
	router.POST("/salary/:id", mwManager.Use(manager.SalaryUpdate()))
	router.GET("/salary/:id", mwManager.Use(manager.GetSalary()))
	router.GET("/salary-group", mwManager.Use(manager.SalaryListByGroupID()))

	router.GlobalOPTIONS = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Access-Control-Request-Method") != "" {
			header := w.Header()
			header.Set("Access-Control-Allow-Methods", "*")
			header.Set("Access-Control-Allow-Origin", "*")
			header.Set("Access-Control-Allow-Headers", "*")
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
