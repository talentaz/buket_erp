package config

const (
	ToBalance     = 1 //payment_type_id = 1 На баланс
	RefundPayment = 8 //payment_type_id = 8 Возврат

	//b24 Order status
	B24_COMPLETED = "FF"
	SEND_TO_FS    = "AP"
	B24_DELIVERED = "DD"
	B24_CANCELED  = "OF"
	SEND_TO_FS_F  = "F"
	SEND_TO_N     = "N"
	SEND_TO_P     = "P"

	//delivery type
	B24_DELIVERY_Y = "Y"
	B24_DELIVERY_N = "N"

	// delivery_id
	B24_DELIVERY = 14
	B24_PICKUP   = 2

	//b24 paid status
	B24_PAID_Y = "Y"
	B24_PAID_N = "N"

	// b24 iblock and iblock_section ID
	B24_IBLOCK_ID         = 68  // iblock_id = 68 : catalog
	B24_IBLOCK_SECTION_ID = 974 // iblock_section_id = 974: golang goods
	B24_CATALOG_GROUP_ID  = 1   // base price (ruble)

	// Zont API credential
	ZontClient   = "buketug@yandex.ru"
	ZontUserName = "buketug"
	ZontPassword = "pOSnB8c2cJa@aKjad"

	// Bitrix24 REST API Base URL
	REST_API_BASE_URL = "https://crm.buket-ug.ru/rest/1/dw8odft3cw3m3vyv/"
)
