package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
)

type ReportFinancialDayCreateReq struct {
	Date                         time.Time `json:"date"`
	Month                        string    `json:"month"`
	Revenue                      int       `json:"revenue"`
	NonCash                      int       `json:"non_cash"`
	TerminalShowcaseNoCommission int       `json:"terminal_showcase_no_commission"`
	AlfaNoCommission             int       `json:"alfa_no_commission"`
	ArturCollection              int       `json:"artur_collection"`
	TotalExpenses                int       `json:"total_expenses"`
	OtherExpenses                int       `json:"other_expenses"`
	PaperTransportExpenses       int       `json:"paper_transport_expenses"`
	HeliumExpenses               int       `json:"helium_expenses"`
	CardPayments                 int       `json:"card_payments"`
	FlowerPurchase               int       `json:"flower_purchase"`
	Cash                         int       `json:"cash"`
	Delivery                     int       `json:"delivery"`
	AlikBalance                  int       `json:"alik_balance"`
	Decoration                   int       `json:"decoration"`
	Discount                     int       `json:"discount"`
	Defective                    int       `json:"defective"`
	Revaluation                  float32   `json:"revaluation"`
	Packaging                    int       `json:"packaging"`
	GoodsPurchase                float32   `json:"goods_purchase"`
	GoodsReceipt                 float32   `json:"goods_receipt"`
	RozaRossiiPurchase           float32   `json:"roza_rossii_purchase"`
	Transport                    int       `json:"transport"`
	GoodsBalance                 float32   `json:"goods_balance"`
	TotalCommission              int       `json:"total_commission"`
	ToPay                        int       `json:"to_pay"`
	ToPayDelivery                int       `json:"to_pay_delivery"`
	SystemEntered                int       `json:"system_entered"`
}

// GenerateDailyFinancialReport is the business logic method for generating daily financial reports
// This method contains NO HTTP dependencies and can be called directly from cron jobs
func (m *Manager) GenerateDailyFinancialReport(dateStr string) error {
	// Parse the date string
	reportDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return fmt.Errorf("invalid date format: %w", err)
	}

	// Get the report data for the date
	report, err := m.getFinancialReportData(reportDate)
	if err != nil {
		return fmt.Errorf("failed to get financial report data: %w", err)
	}

	// Check if report already exists for this date
	existReport, err := m.reportRepo.GetByDate(reportDate)
	if err != nil {
		return fmt.Errorf("failed to check existing report: %w", err)
	}

	// If report exists, use its ID; otherwise create new
	if existReport != nil && existReport.ID != 0 {
		report.ID = existReport.ID
		log.Infof("Found existing financial report for date: %s (ID: %d)", dateStr, existReport.ID)
	}

	// Create or update the report
	if _, err := m.reportRepo.Create(report); err != nil {
		return fmt.Errorf("failed to create financial report: %w", err)
	}

	log.Infof("Successfully processed financial report for date: %s", dateStr)
	return nil
}

// getFinancialReportData retrieves all financial data for a specific date
func (m *Manager) getFinancialReportData(reportDate time.Time) (*model.FinancialReportDay, error) {
	startTime := time.Date(reportDate.Year(), reportDate.Month(), reportDate.Day(), 0, 0, 0, 0, reportDate.Location())
	endTime := startTime.Add(24 * time.Hour)

	report := &model.FinancialReportDay{
		Date:  reportDate,
		Month: reportDate.Format("2006-01"),
	}

	// Get revenue
	revenue, err := m.paymentRepo.CalcRevenueByMonth(startTime, endTime)
	if err != nil {
		log.Errorf("error getting revenue: %v", err)
	} else {
		report.Revenue = revenue
	}

	// Get non-cash payments
	nonCash, err := m.paymentRepo.CalculateNonCash(startTime, endTime)
	if err != nil {
		log.Errorf("error getting non-cash payments: %v", err)
	} else {
		report.NonCash = nonCash
	}

	// Get Alik balance (using Bill field from Client model)
	alik, err := m.clientRepo.GetByID(145)
	if err != nil {
		log.Errorf("error getting Alik balance: %v", err)
	} else if alik != nil {
		report.AlikBalance = alik.Bill
	}

	// Get delivery to pay
	toPayDelivery, err := m.bouquetRepo.CalculateToPayDelivery(startTime, endTime)
	if err != nil {
		log.Errorf("error getting delivery to pay: %v", err)
	} else {
		report.ToPayDelivery = toPayDelivery
	}

	return report, nil
}

func (m *Manager) ReportFinancialDayCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		req := &ReportFinancialDayCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		reportDay := &model.FinancialReportDay{
			Date:                         req.Date,
			Month:                        req.Month,
			Revenue:                      req.NonCash,
			NonCash:                      req.NonCash,
			TerminalShowcaseNoCommission: req.TerminalShowcaseNoCommission,
			AlfaNoCommission:             req.AlfaNoCommission,
			ArturCollection:              req.ArturCollection,
			TotalExpenses:                req.TotalExpenses,
			OtherExpenses:                req.OtherExpenses,
			PaperTransportExpenses:       req.PaperTransportExpenses,
			HeliumExpenses:               req.HeliumExpenses,
			CardPayments:                 req.CardPayments,
			FlowerPurchase:               req.FlowerPurchase,
			Cash:                         req.Cash,
			Delivery:                     req.Delivery,
			AlikBalance:                  req.AlikBalance,
			Decoration:                   req.Decoration,
			Discount:                     req.Discount,
			Defective:                    req.Defective,
			Revaluation:                  req.Revaluation,
			Packaging:                    req.Packaging,
			GoodsPurchase:                req.GoodsPurchase,
			GoodsReceipt:                 req.GoodsReceipt,
			RozaRossiiPurchase:           req.RozaRossiiPurchase,
			Transport:                    req.Transport,
			GoodsBalance:                 req.GoodsBalance,
			TotalCommission:              req.TotalCommission,
			ToPay:                        req.ToPay,
			ToPayDelivery:                req.ToPayDelivery,
			SystemEntered:                req.SystemEntered,
		}

		// create date to store table
		createStore, err := m.reportRepo.Create(reportDay)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, createStore)
	}
}

func (m *Manager) ReportFinancialDay() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		date := request.URL.Query().Get("date")

		var startTime, endTime, reportDate time.Time
		var Month string
		var err error
		// Check if date matches YYYY-MM-DD format
		if isDailyFormat(date) {
			// Use specific logic for daily reports
			reportDate, err = time.Parse(layoutISO, date)
			if err != nil || reportDate.IsZero() {
				m.jsonResponseError(writer, errors.New("invalid date format, expected YYYY-MM-DD"), http.StatusBadRequest)
				return
			}

			Month = ""
			gmtOffset := time.Hour * 4
			startTime = time.Date(reportDate.Year(), reportDate.Month(), reportDate.Day(), 21, 0, 0, 0, time.UTC).
				Add(-24 * time.Hour).
				Add(-gmtOffset)
			endTime = time.Date(reportDate.Year(), reportDate.Month(), reportDate.Day(), 21, 0, 0, 0, time.UTC).
				Add(-gmtOffset)
		} else {
			// Use general parser for other formats (like YYYY-MM)
			startTime, endTime, err = parseAndCalculateTimeRange(date)
			if err != nil {
				m.jsonResponseError(writer, err, http.StatusBadRequest)
				return
			}
			reportDate = time.Time{}
			Month = date
		}

		goodsBalance, err := m.goodRepo.GetStockBalance()
		if err != nil {
			log.Errorf("error getting goods balance: %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		alik, err := m.clientRepo.GetByID(145)
		if err != nil {
			log.Errorf("error getting Alik balance: %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		toPayDelivery, err := m.bouquetRepo.CalculateToPayDelivery(startTime, endTime)
		if err != nil {
			log.Errorf("error getting Alik balance: %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		revenue, err := m.paymentRepo.CalcRevenueByMonth(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		nonCash, err := m.paymentRepo.CalculateNonCash(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		terminalAmount, err := m.paymentRepo.CalculateTerminalShowcase(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		alfaPayments, err := m.paymentRepo.CalculateAlfaPayments(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		arturCollection, err := m.paymentRepo.CalculateArturCollection(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		totalExpenses, err := m.paymentRepo.CalculateTotalExpenses(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		otherExpenses, err := m.paymentRepo.CalculateOtherExpenses(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		paperTransportExpenses, err := m.paymentRepo.CalculatePaperTransportExpenses(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		heliumExpenses, err := m.paymentRepo.CalculateHeliumExpenses(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		cardPayments, err := m.paymentRepo.CalculateCardPayments(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		flowerPurchase, err := m.paymentRepo.CalculateFlowerPurchase(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		cash, err := m.paymentRepo.CalculateCash(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		delivery, err := m.bouquetRepo.CalculateDelivery(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		decoration, err := m.bouquetRepo.CalculateDecoration(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		discount, err := m.bouquetRepo.CalculateDiscount(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		defective, err := m.paymentRepo.CalculateDefective(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		packaging, err := m.paymentRepo.CalculatePackaging(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		transport, err := m.paymentRepo.CalculateTransport(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		totalCommission, err := m.paymentRepo.CalculateCommission(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		systemEntered, err := m.paymentRepo.CalculateSystemEntered(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		revaluation, err := m.purchaseRepo.CalculateRevaluation(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		goodsPurchase, err := m.purchaseRepo.CalculateGoodsPurchase(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		goodsReceipt, err := m.purchaseRepo.CalculateGoodsReceipt(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		rozaRossii, err := m.purchaseRepo.CalculateRozaRossii(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		toPay, err := m.bouquetRepo.CalculateToPay(startTime, endTime)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusNotFound)
			return
		}

		// Calculate report values (similar to Python logic)
		report := &model.FinancialReportDay{
			Date:                         reportDate,
			Month:                        Month,
			Revenue:                      revenue, // it's revenue logic
			NonCash:                      nonCash,
			TerminalShowcaseNoCommission: terminalAmount,
			AlfaNoCommission:             alfaPayments,
			ArturCollection:              arturCollection,
			TotalExpenses:                totalExpenses,
			OtherExpenses:                otherExpenses,
			PaperTransportExpenses:       paperTransportExpenses,
			HeliumExpenses:               heliumExpenses,
			CardPayments:                 cardPayments,
			FlowerPurchase:               flowerPurchase,
			Cash:                         cash,
			Delivery:                     delivery,
			AlikBalance:                  alik.Bill,
			Decoration:                   decoration,
			Discount:                     discount,
			Defective:                    defective,
			Revaluation:                  revaluation,
			Packaging:                    packaging,
			GoodsPurchase:                goodsPurchase,
			GoodsReceipt:                 goodsReceipt,
			RozaRossiiPurchase:           rozaRossii,
			Transport:                    transport,
			GoodsBalance:                 goodsBalance,
			TotalCommission:              totalCommission,
			ToPay:                        toPay,
			ToPayDelivery:                toPayDelivery,
			SystemEntered:                systemEntered,
		}

		// add Id if exisitng report data
		existReport, err := m.reportRepo.GetByDate(reportDate)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		// If existReport is nil, set report.ID to 0
		if existReport == nil || existReport.ID == 0 {
			// report.ID = 0 // No existing report found
		} else {
			report.ID = existReport.ID // Update the report ID if it exists
		}

		m.jsonResponse(writer, http.StatusOK, report)
	}
}

func isDailyFormat(date string) bool {
	parts := strings.Split(date, "-")
	return len(parts) == 3 && len(parts[0]) == 4 && len(parts[1]) == 2 && len(parts[2]) == 2
}

func (m *Manager) ReportFinancialMonth() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		date := request.URL.Query().Get("date")
		if date == "" {
			m.jsonResponse(writer, http.StatusBadRequest, map[string]string{
				"error": "date parameter is required",
			})
			return
		}

		startDate, endDate, err := GetMonthRange(date)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		report, err := m.reportRepo.GetByMonth(startDate, endDate)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, report)
	}
}

func GetMonthRange(monthStr string) (time.Time, time.Time, error) {
	// Validate input format
	if len(monthStr) != 7 || monthStr[4] != '-' {
		return time.Time{}, time.Time{}, errors.New("invalid format, expected YYYY-MM")
	}

	// Parse year and month
	year, err := strconv.Atoi(monthStr[:4])
	if err != nil || year < 1 {
		return time.Time{}, time.Time{}, errors.New("invalid year")
	}

	month, err := strconv.Atoi(monthStr[5:])
	if err != nil || month < 1 || month > 12 {
		return time.Time{}, time.Time{}, errors.New("invalid month")
	}

	// Calculate dates
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(year, time.Month(month)+1, 0, 23, 59, 59, 999999999, time.UTC)

	return startDate, endDate, nil
}
