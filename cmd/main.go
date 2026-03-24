package main

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/caarlos0/env"
	_ "github.com/go-sql-driver/mysql"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/julienschmidt/httprouter"
	_ "github.com/lib/pq"
	"github.com/robfig/cron/v3"
	log "github.com/sirupsen/logrus"
	_ "gitlab.com/mgpapikyan/fsongo/docs"
	"gitlab.com/mgpapikyan/fsongo/internal/app"
	"gitlab.com/mgpapikyan/fsongo/internal/bootstrap"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
)

// @securityDefinitions.apikey  ApiKeyAuth
// @in                          header
// @name                        x-token

func main() {
	cfg := loadCfg()

	db, err := bootstrap.NewDB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	// db migrate
	migrationPath := getMigrationPath()

	m, err := migrate.New(
		"file://"+filepath.ToSlash(migrationPath),
		cfg.PgDSN)

	if err != nil {
		log.Fatal(err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal(err)
	}

	log.Println("Migration done")
	// logger
	bootstrap.InitLogger(cfg)

	// repo
	userRepo := repository.NewUserRepo(db)
	groupRepo := repository.NewGroupRepo(db)
	goodRepo := repository.NewGoodRepo(db)
	clientRepo := repository.NewClientRepo(db)
	purchaseRepo := repository.NewPurchaseRepo(db)
	orderRepo := repository.NewOrderRepo(db)
	bouquetRepo := repository.NewBouquetRepo(db)
	paymentRepo := repository.NewPaymentRepo(db)
	paymentTypeRepo := repository.NewPaymentTypeRepo(db)
	historyRepo := repository.NewHistoryRepo(db)
	billHistoryRepo := repository.NewBillHistoryRepo(db)
	bouquetSyncRepo := repository.NewBouquetSyncRepo(db)
	settingRemoteRepo := repository.NewSettingRemoteRepo(db)
	fieldMappingRepo := repository.NewFieldMappingRepo(db)
	reportRepo := repository.NewReportRepo(db)
	storeRepo := repository.NewStoreRepo(db)
	pageRepo := repository.NewPageRepo(db)
	bankRepo := repository.NewBankRepo(db)
	salaryRepo := repository.NewSalaryRepo(db)
	factory := repository.NewFactory(db)
	// router, manager
	manager := app.NewManager(
		cfg,
		userRepo,
		groupRepo,
		goodRepo,
		clientRepo,
		purchaseRepo,
		orderRepo,
		bouquetRepo,
		paymentRepo,
		paymentTypeRepo,
		historyRepo,
		billHistoryRepo,
		bouquetSyncRepo,
		settingRemoteRepo,
		fieldMappingRepo,
		reportRepo,
		storeRepo,
		pageRepo,
		bankRepo,
		salaryRepo,
		factory,
	)
	router := httprouter.New()

	bootstrap.InitRouter(cfg, router, manager)

	// Initialize the cron scheduler
	c := cron.New()

	// Cron Job 1: Process Bitrix24 Orders (every minute)
	// This calls business logic directly, bypassing HTTP handlers
	_, err = c.AddFunc("@every 2m", func() {
		log.Println("Cron job: Processing Bitrix24 orders")
		setting, err := settingRemoteRepo.GetByID(1)
		if err != nil {
			log.Errorf("Cron job error fetching settings: %v", err)
			return
		}

		if setting.ID == 1 && setting.UserID > 0 && setting.CronIsActive {
			if err := manager.ProcessBitOrderCreate(setting.UserID); err != nil {
				log.Errorf("Cron job error processing orders: %v", err)
			} else {
				log.Infof("Cron job completed: Bitrix24 orders processed successfully")
			}
		}
	})
	if err != nil {
		log.Fatalf("Error adding Bitrix24 order cron job: %v", err)
	}

	// Cron Job 2: Bouquet Manual Sync (every minute)
	// This calls business logic directly, bypassing HTTP handlers
	_, err = c.AddFunc("@every 3m", func() {
		log.Println("Cron job: Syncing bouquet stock to Bitrix24")
		setting, err := settingRemoteRepo.GetByID(1)
		if err != nil {
			log.Errorf("Cron job error fetching settings: %v", err)
			return
		}

		if setting.ID == 1 && setting.GoodsStockCronActive {
			if err := manager.SyncBouquetStockManually(); err != nil {
				log.Errorf("Cron job error syncing bouquets: %v", err)
			} else {
				log.Infof("Cron job completed: Bouquet stock synced successfully")
			}
		}
	})
	if err != nil {
		log.Fatalf("Error adding bouquet sync cron job: %v", err)
	}

	// Cron Job 3: Daily Financial Report (runs at 23:59 every day)
	// This calls business logic directly, bypassing HTTP handlers
	_, err = c.AddFunc("59 23 * * *", func() {
		log.Println("Cron job: Generating daily financial report")

		today := time.Now().Format("2006-01-02")
		if err := manager.GenerateDailyFinancialReport(today); err != nil {
			log.Errorf("Cron job error generating financial report: %v", err)
		} else {
			log.Infof("Cron job completed: Daily financial report generated successfully")
		}
	})
	if err != nil {
		log.Fatalf("Error adding daily financial report cron job: %v", err)
	}

	// Start the cron scheduler
	c.Start()
	defer c.Stop()

	log.Infof("server start on port %s", cfg.BindAddr)
	if err := http.ListenAndServe(cfg.BindAddr, router); err != nil {
		log.Fatalf("err start server %v", err)
	}
}

func loadCfg() *config.Config {
	cfg := &config.Config{}
	if err := env.Parse(cfg); err != nil {
		log.Fatalf("Error load config %+v\n", err)
	}

	return cfg
}

func getMigrationPath() string {
	// Get current working directory
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	// Check if we're running in a container or local
	if _, err := os.Stat(filepath.Join(wd, "db", "migrations")); err == nil {
		return filepath.Join(wd, "db", "migrations")
	}

	// Fallback to runtime caller approach
	_, filename, _, _ := runtime.Caller(0)
	projectRoot := filepath.Dir(filepath.Dir(filename))
	return filepath.Join(projectRoot, "db", "migrations")
}
