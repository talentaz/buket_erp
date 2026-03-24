package app

import (
	"encoding/json"
	"fmt"
	"net/http"

	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
)

type Error struct {
	Err string `json:"error"`
}

type Manager struct {
	cfg               *config.Config
	userRepo          *repository.UserRepository
	groupRepo         *repository.GroupRepository
	goodRepo          *repository.GoodRepository
	clientRepo        *repository.ClientRepository
	purchaseRepo      *repository.PurchaseRepository
	orderRepo         *repository.OrderRepository
	bouquetRepo       *repository.BouquetRepository
	paymentRepo       *repository.PaymentRepository
	paymentTypeRepo   *repository.PaymentTypeRepository
	historyRepo       *repository.HistoryRepository
	billHistoryRepo   *repository.BillHistoryRepository
	bouquetSyncRepo   *repository.BouquetSyncRepository
	settingRemoteRepo *repository.SettingRemoteRepository
	fieldMappingRepo  *repository.FieldMappingRepository
	reportRepo        *repository.ReportRepository
	storeRepo         *repository.StoreRepository
	pageRepo          *repository.PageRepository
	bankRepo          *repository.BankRepository
	salaryRepo        *repository.SalaryRepository
	factory           *repository.Factory
}

func NewManager(
	cfg *config.Config,
	userRepo *repository.UserRepository,
	groupRepo *repository.GroupRepository,
	goodRepo *repository.GoodRepository,
	clientRepo *repository.ClientRepository,
	purchaseRepo *repository.PurchaseRepository,
	orderRepo *repository.OrderRepository,
	bouquetRepo *repository.BouquetRepository,
	paymentRepo *repository.PaymentRepository,
	paymentTypeRepo *repository.PaymentTypeRepository,
	historyRepo *repository.HistoryRepository,
	billHistoryRepo *repository.BillHistoryRepository,
	bouquetSyncRepo *repository.BouquetSyncRepository,
	settingRemoteRepo *repository.SettingRemoteRepository,
	fieldMappingRepo *repository.FieldMappingRepository,
	reportRepo *repository.ReportRepository,
	storeRepo *repository.StoreRepository,
	pageRepo *repository.PageRepository,
	bankRepo *repository.BankRepository,
	salaryRepo *repository.SalaryRepository,
	factory *repository.Factory,
) *Manager {
	return &Manager{
		cfg:               cfg,
		userRepo:          userRepo,
		groupRepo:         groupRepo,
		goodRepo:          goodRepo,
		clientRepo:        clientRepo,
		purchaseRepo:      purchaseRepo,
		orderRepo:         orderRepo,
		bouquetRepo:       bouquetRepo,
		paymentRepo:       paymentRepo,
		paymentTypeRepo:   paymentTypeRepo,
		historyRepo:       historyRepo,
		billHistoryRepo:   billHistoryRepo,
		bouquetSyncRepo:   bouquetSyncRepo,
		settingRemoteRepo: settingRemoteRepo,
		fieldMappingRepo:  fieldMappingRepo,
		reportRepo:        reportRepo,
		storeRepo:         storeRepo,
		pageRepo:          pageRepo,
		bankRepo:          bankRepo,
		salaryRepo:        salaryRepo,
		factory:           factory,
	}
}

func (m *Manager) jsonResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	header := w.Header()
	header.Set("Access-Control-Allow-Methods", "*")
	header.Set("Access-Control-Allow-Origin", "*")
	header.Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	b, _ := json.Marshal(data)
	_, err := w.Write(b)
	if err != nil {
		fmt.Println(err)
	}
}

func (m *Manager) jsonResponseError(w http.ResponseWriter, errMsg error, code int) {
	header := w.Header()
	header.Set("Access-Control-Allow-Methods", "*")
	header.Set("Access-Control-Allow-Origin", "*")
	header.Set("Content-Type", "application/json")

	w.WriteHeader(code)
	errResp := &Error{Err: errMsg.Error()}

	b, _ := json.Marshal(errResp)
	_, err := w.Write(b)
	if err != nil {
		log.Error(err)
	}
}

func (m *Manager) handleHttpResponse(resp *http.Response, result interface{}) error {
	defer resp.Body.Close()

	// Check the response status
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("received non-200 response: %s", resp.Status)
	}

	// Decode the response body
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	// Handle the result for API error
	if resMap, ok := result.(map[string]interface{}); ok {
		if resMap["error"] != nil {
			return fmt.Errorf("API error: %v", resMap["error"])
		}
	}

	return nil
}
