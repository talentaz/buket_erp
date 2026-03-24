package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

type SettingRemoteCreateReq struct {
	User                  string `json:"user"`
	DB                    string `json:"db"`
	Password              string `json:"password"`
	Host                  string `json:"host"`
	StoreID               int    `json:"store_id"`
	ClientID              int    `json:"client_id"`
	UserID                int    `json:"user_id"`
	CollectorID           int    `json:"collector_id"`
	CronIsActive          bool   `json:"cron_is_active"`
	GoodsSyncActive       bool   `json:"goods_sync_active"`
	GoodsStockCronActive  bool   `json:"goods_stock_cron_active"`
	IpAddress             string `json:"ip_address"`
	Active                bool   `json:"active"`
}

func (m *Manager) GetSettingRemoteList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		settingRemote, err := m.settingRemoteRepo.GetSettingRemoteList()
		if err != nil {
			log.Errorf("err get setting remote list %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, settingRemote)
	}
}

func (m *Manager) SettingRemoteCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &SettingRemoteCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, errors.New("err create setting remote"), http.StatusInternalServerError)
			return
		}

		settingRemote := &model.SettingRemote{
			User:                  req.User,
			Password:              req.Password,
			DB:                    req.DB,
			Host:                  req.Host,
			StoreID:               req.StoreID,
			ClientID:              req.ClientID,
			UserID:                req.UserID,
			CollectorID:           req.CollectorID,
			CronIsActive:          req.CronIsActive,
			IpAddress:             req.IpAddress,
			Active:                req.Active,
			GoodsSyncActive:       req.GoodsSyncActive,
			GoodsStockCronActive:  req.GoodsStockCronActive,
		}

		// create date to setting_remote table
		createSettingRemote, err := m.settingRemoteRepo.Create(settingRemote)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, createSettingRemote)
	}
}

func (m *Manager) GetSettingRemote() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		ID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}
		settingRemote, err := m.settingRemoteRepo.GetSettingRemote(ID)
		if err != nil {
			log.Errorf("err get setting remote list %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, settingRemote)
	}
}
func (m *Manager) SettingRemoteUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		ID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		// get setting remote data by id
		settingRemote, err := m.settingRemoteRepo.GetByID(ID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		// get request param
		req := &SettingRemoteCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		// update data by param
		settingRemote.User = req.User
		settingRemote.Password = req.Password
		settingRemote.DB = req.DB
		settingRemote.Host = req.Host
		settingRemote.StoreID = req.StoreID
		settingRemote.ClientID = req.ClientID
		settingRemote.Active = req.Active
		settingRemote.UserID = req.UserID
		settingRemote.CollectorID = req.CollectorID
		settingRemote.CronIsActive = req.CronIsActive
		settingRemote.IpAddress = req.IpAddress
		settingRemote.GoodsSyncActive = req.GoodsSyncActive
		settingRemote.GoodsStockCronActive = req.GoodsStockCronActive
		// update data by id
		if err := m.settingRemoteRepo.Update(settingRemote); err != nil {
			log.Errorf("err update client %v", err)
			m.jsonResponseError(writer, errors.New("err update client"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, settingRemote)
	}
}

func (m *Manager) SettingRemoteRest() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		tx := m.factory.Tx()
		if errUpdateOrder := m.orderRepo.UpdateBitOrderID(); errUpdateOrder != nil {
			log.Errorf("err create order %v", errUpdateOrder)
			m.jsonResponseError(writer, errors.New("err update order"), http.StatusInternalServerError)
			return
		}

		// get latest id of b24 order
		latestID, err := m.GetLatestOrderID()
		if err != nil {
			log.Println("Error fetching latest order ID:", err)
		} else {
			log.Println("Latest Order ID is:", latestID)
		}

		// insert latestID to order
		if err := tx.OrderRepo.UpdateBit24ID(latestID); err != nil {
			log.Errorf("err update client %v", err)
			_ = tx.Rollback()
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, "ok")
	}
}

func (m *Manager) GetLatestOrderID() (int, error) {
	db, err := m.B24Connect()
	if err != nil {
		return 0, fmt.Errorf("Failed to connect to B24 database: %v", err)
	}
	defer db.Close()

	var latestID int
	query := "SELECT ID FROM b_sale_order ORDER BY ID DESC LIMIT 1"

	// Execute the query and scan the result into latestID
	err = db.QueryRow(query).Scan(&latestID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("No rows found")
		}
		return 0, err
	}

	return latestID, nil
}
