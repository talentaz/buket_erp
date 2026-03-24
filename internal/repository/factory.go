package repository

import "gorm.io/gorm"

type Factory struct {
	db                *gorm.DB
	UserRepo          *UserRepository
	GroupRepo         *GroupRepository
	GoodRepo          *GoodRepository
	ClientRepo        *ClientRepository
	PurchaseRepo      *PurchaseRepository
	OrderRepo         *OrderRepository
	BouquetRepo       *BouquetRepository
	PaymentRepo       *PaymentRepository
	PaymentTypeRepo   *PaymentTypeRepository
	HistoryRepo       *HistoryRepository
	BouquetSyncRepo   *BouquetSyncRepository
	SettingRemoteRepo *SettingRemoteRepository
	FieldMappingRepo  *FieldMappingRepository
	BillHistoryRepo   *BillHistoryRepository
	PageRepo          *PageRepository
	BankRepo          *BankRepository
	SalaryRepo        *SalaryRepository
}

func NewFactory(db *gorm.DB) *Factory {
	return &Factory{
		db:                db,
		UserRepo:          NewUserRepo(db),
		GroupRepo:         NewGroupRepo(db),
		GoodRepo:          NewGoodRepo(db),
		ClientRepo:        NewClientRepo(db),
		PurchaseRepo:      NewPurchaseRepo(db),
		OrderRepo:         NewOrderRepo(db),
		BouquetRepo:       NewBouquetRepo(db),
		PaymentRepo:       NewPaymentRepo(db),
		PaymentTypeRepo:   NewPaymentTypeRepo(db),
		HistoryRepo:       NewHistoryRepo(db),
		BouquetSyncRepo:   NewBouquetSyncRepo(db),
		SettingRemoteRepo: NewSettingRemoteRepo(db),
		FieldMappingRepo:  NewFieldMappingRepo(db),
		BillHistoryRepo:   NewBillHistoryRepo(db),
		SalaryRepo:        NewSalaryRepo(db),
		BankRepo:          NewBankRepo(db),
	}
}

func (f *Factory) Tx() *TxFactory {
	tx := f.db.Begin()
	return newTxFactory(tx)
}

type TxFactory struct {
	*Factory
	db *gorm.DB
}

func newTxFactory(db *gorm.DB) *TxFactory {
	f := NewFactory(db)
	return &TxFactory{
		db:      db,
		Factory: f,
	}
}

func (f *TxFactory) Rollback() error {
	return f.db.Rollback().Error
}

func (f *TxFactory) Commit() error {
	return f.db.Commit().Error
}
