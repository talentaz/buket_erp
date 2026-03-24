package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
)

type bitrixEnvelope struct {
	Result           json.RawMessage `json:"result"`
	Error            string          `json:"error"`
	ErrorDescription string          `json:"error_description"`
	Next             *int            `json:"next"`
}

func bitrixBaseURL() string {
	base := strings.TrimSpace(os.Getenv("BITRIX_WEBHOOK_URL"))
	if base == "" {
		base = config.REST_API_BASE_URL
	}
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return base
}

func (m *Manager) bitrixCall(method string, params any, out any) (*bitrixEnvelope, error) {
	url := bitrixBaseURL() + method

	body, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var env bitrixEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Error != "" {
		return &env, fmt.Errorf("bitrix error: %s: %s", env.Error, env.ErrorDescription)
	}
	if out != nil {
		if err := json.Unmarshal(env.Result, out); err != nil {
			return &env, err
		}
	}
	return &env, nil
}

func (m *Manager) backupBitrixProduct(productID int) error {
	if productID == 0 {
		return nil
	}

	var productResp map[string]any
	if _, err := m.bitrixCall("catalog.product.get", map[string]any{"id": productID}, &productResp); err != nil {
		return err
	}

	var priceResp map[string]any
	_, _ = m.bitrixCall("catalog.price.list", map[string]any{
		"filter": map[string]any{"productId": productID},
	}, &priceResp)

	payload := map[string]any{
		"product_id": productID,
		"product":    productResp,
		"prices":     priceResp,
		"backed_at":  time.Now().Format(time.RFC3339),
	}

	dir := "/root/fsongo/backups"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	file := filepath.Join(dir, fmt.Sprintf("bitrix_backup_%s.jsonl", time.Now().Format("2006-01-02")))
	f, err := os.OpenFile(file, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	line, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		return err
	}

	log.WithField("product_id", productID).Info("Bitrix product backed up")
	return nil
}

func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}

func toInt(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case int64:
		return int(t)
	case json.Number:
		i, _ := t.Int64()
		return int(i)
	case string:
		var i int
		fmt.Sscanf(t, "%d", &i)
		return i
	default:
		return 0
	}
}

func toFloat64(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case json.Number:
		f, _ := t.Float64()
		return f
	case string:
		var f float64
		fmt.Sscanf(t, "%f", &f)
		return f
	default:
		return 0
	}
}

func (m *Manager) setBitrixPrice(productID int, price float64) error {
	if productID == 0 {
		return nil
	}

	// try find existing price
	var priceResp map[string]any
	_, err := m.bitrixCall("catalog.price.list", map[string]any{
		"filter": map[string]any{"productId": productID},
	}, &priceResp)
	if err != nil {
		return err
	}

	var priceID int
	if pricesAny, ok := priceResp["prices"]; ok {
		if prices, ok := pricesAny.([]any); ok {
			for _, p := range prices {
				if pm, ok := p.(map[string]any); ok {
					if toInt(pm["productId"]) == productID && toInt(pm["catalogGroupId"]) == config.B24_CATALOG_GROUP_ID {
						priceID = toInt(pm["id"])
						break
					}
				}
			}
		}
	}

	if priceID != 0 {
		_, err = m.bitrixCall("catalog.price.update", map[string]any{
			"id": priceID,
			"fields": map[string]any{
				"price":          price,
				"currency":       "RUB",
				"productId":      productID,
				"catalogGroupId": config.B24_CATALOG_GROUP_ID,
			},
		}, nil)
		return err
	}

	_, err = m.bitrixCall("catalog.price.add", map[string]any{
		"fields": map[string]any{
			"price":          price,
			"currency":       "RUB",
			"productId":      productID,
			"catalogGroupId": config.B24_CATALOG_GROUP_ID,
		},
	}, nil)
	return err
}

func (m *Manager) setBitrixOrderStatus(orderID int, statusID int) error {
	if orderID == 0 {
		return nil
	}

	var newStatusValue string
	if statusID != 0 {
		switch statusID {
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

	_, err := m.bitrixCall("sale.order.status.set", map[string]any{
		"id":       orderID,
		"statusId": newStatusValue,
	}, nil)
	return err
}

func (m *Manager) getOrCreateContactID(name string, phone string) (int, error) {
	reg := ExtractPhoneNumber(phone)
	if reg.Valid {
		phone = reg.String
	}
	if phone == "" {
		return 0, fmt.Errorf("empty phone for contact")
	}
	var listResp []map[string]any
	if _, err := m.bitrixCall("crm.contact.list", map[string]any{
		"filter": map[string]any{"PHONE": phone},
		"select": []string{"ID"},
	}, &listResp); err != nil {
		return 0, err
	}
	if len(listResp) > 0 {
		return toInt(listResp[0]["ID"]), nil
	}
	if name == "" {
		name = "Клиент"
	}
	fields := map[string]any{
		"NAME":    name,
		"TYPE_ID": "CLIENT",
		"PHONE": []map[string]any{
			{"VALUE": phone, "VALUE_TYPE": "WORK"},
		},
	}
	var contactID int
	if _, err := m.bitrixCall("crm.contact.add", map[string]any{"fields": fields}, &contactID); err != nil {
		return 0, err
	}
	return contactID, nil
}
