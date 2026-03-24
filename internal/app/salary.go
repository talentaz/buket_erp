package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
)

type SalaryCreateReq struct {
	UserID         int     `json:"user_id"`
	UserGroupID    int     `json:"user_group_id"`
	TotalAmount    int     `json:"total_amount"`
	EffectiveDate  string  `json:"effective_date"`
	WorkDay        float32 `json:"work_day"`
	Revenue        int     `json:"revenue"`
	Vacation       float32 `json:"vacation"`
	VacationActive bool    `json:"vacation_active"`
	Defect         int     `json:"defect"`
	Prepay         int     `json:"prepay"`
}

type SalaryUpdateReq struct {
	UserID         int     `json:"user_id"`
	UserGroupID    int     `json:"user_group_id"`
	TotalAmount    int     `json:"total_amount"`
	EffectiveDate  string  `json:"effective_date"`
	WorkDay        float32 `json:"work_day"`
	Revenue        int     `json:"revenue"`
	Vacation       float32 `json:"vacation"`
	VacationActive bool    `json:"vacation_active"`
	Defect         int     `json:"defect"`
	Prepay         int     `json:"prepay"`
}

func (m *Manager) SalaryList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		page, _ := strconv.Atoi(request.URL.Query().Get("page"))
		pageLimit, _ := strconv.Atoi(request.URL.Query().Get("page_limit"))
		userID, _ := strconv.Atoi(request.URL.Query().Get("user_id"))

		filter := repository.SalaryFilter{
			Page:  1,
			Limit: 50,
		}

		if page > 1 {
			filter.Page = page
		}

		if pageLimit >= 1 {
			filter.Limit = pageLimit
		}

		if userID > 0 {
			filter.UserID = userID
		}

		var startDate time.Time
		startDate, _ = time.Parse(layoutISO, request.URL.Query().Get("start_date"))
		if !startDate.IsZero() {
			filter.StartDate = startDate
		}

		var endDate time.Time
		endDate, _ = time.Parse(layoutISO, request.URL.Query().Get("end_date"))
		if !endDate.IsZero() {
			filter.EndDate = endDate
		}

		salary, err := m.salaryRepo.List(filter)
		if err != nil {
			log.Errorf("err get list client %v", err)
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, salary)
	}
}

func (m *Manager) SalaryCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		var requests []SalaryCreateReq
		decoder := json.NewDecoder(request.Body)
		// Decode the JSON array into your slice
		if err := decoder.Decode(&requests); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errGetUser, http.StatusInternalServerError)
			return
		}

		existSalary, err := m.salaryRepo.ExistSalaryDate(requests[0].EffectiveDate)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		if existSalary {
			m.jsonResponseError(writer, errors.New("Salary is created already."), http.StatusInternalServerError)
			return
		}

		var salaryModels []*model.Salary
		for _, req := range requests {
			tx := m.factory.Tx()
			salary := &model.Salary{
				UserID:         req.UserID,
				UserGroupID:    req.UserGroupID,
				CreatedByID:    currentUser.ID,
				TotalAmount:    req.TotalAmount,
				EffectiveDate:  req.EffectiveDate,
				WorkDay:        req.WorkDay,
				Revenue:        req.Revenue,
				Vacation:       req.Vacation,
				VacationActive: req.VacationActive,
				Defect:         req.Defect,
				Prepay:         req.Prepay,
			}
			salaryModel, err := tx.SalaryRepo.Create(salary)
			if err != nil {
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
			if err := tx.Commit(); err != nil {
				m.jsonResponseError(writer, err, http.StatusInternalServerError)
				return
			}
			salaryModels = append(salaryModels, salaryModel)

		}

		m.jsonResponse(writer, http.StatusCreated, salaryModels)
	}
}

func (m *Manager) SalaryUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		salaryID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		// get store data by id
		salary, err := m.salaryRepo.GetByID(salaryID)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		// get request param
		req := &SalaryUpdateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			log.Error(err)
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		// update data by param
		salary.Revenue = req.Revenue
		salary.Defect = req.Defect
		salary.TotalAmount = req.TotalAmount
		salary.WorkDay = req.WorkDay
		salary.Vacation = req.Vacation
		salary.VacationActive = req.VacationActive
		salary.Prepay = req.Prepay

		// update data by id
		if err := m.salaryRepo.Update(salary); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, salary)
	}
}

func (m *Manager) SalaryListByGroupID() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		groupID, _ := strconv.Atoi(request.URL.Query().Get("group_id"))

		salaryDate := request.URL.Query().Get("date")
		if salaryDate == "" {
			m.jsonResponseError(writer, errors.New("date parameter is required"), http.StatusBadRequest)
			return
		}

		startTime, endTime, err := parseAndCalculateTimeRange(salaryDate)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		// Get user list by group ID
		users, err := m.userRepo.GetUsersByGroupID(groupID)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		// Get 1 month revenue
		revenue, err := m.paymentRepo.CalcRevenueByMonth(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		// Get 1 month defect
		defect, err := m.paymentRepo.CalcDefectAmount(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		// Create a response structure to hold user data along with revenue and defect
		var responseData []map[string]interface{}

		for _, user := range users {
			userData := map[string]interface{}{
				"user":    user, // Assuming user is a pointer to model.User
				"revenue": revenue,
				"defect":  defect,
			}
			responseData = append(responseData, userData)
		}

		m.jsonResponse(writer, http.StatusCreated, responseData)
	}
}

// get start and end date from yyyy-mm date
func parseAndCalculateTimeRange(dateParam string) (startTime time.Time, endTime time.Time, err error) {
	// Parse the input date (yyyy-mm format)
	reportDate, err := time.Parse("2006-01", dateParam)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid date format, expected yyyy-mm: %v", err)
	}

	// Calculate start time (last day of previous month at 17:00)
	firstOfMonth := time.Date(reportDate.Year(), reportDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	lastDayOfPrevMonth := firstOfMonth.Add(-24 * time.Hour)
	startTime = time.Date(
		lastDayOfPrevMonth.Year(),
		lastDayOfPrevMonth.Month(),
		lastDayOfPrevMonth.Day(),
		17, 0, 0, 0, time.UTC,
	)

	// Calculate end time (last day of current month at 17:00)
	lastDayOfMonth := time.Date(
		reportDate.Year(),
		reportDate.Month()+1,
		0, // day 0 means last day of previous month
		17, 0, 0, 0, time.UTC,
	)
	endTime = lastDayOfMonth

	return startTime, endTime, nil
}

func (m *Manager) GetSalary() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		ID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		salary, err := m.salaryRepo.GetByID(ID)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, salary)
	}
}
