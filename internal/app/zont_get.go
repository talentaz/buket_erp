package app

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
)

type DeviceTree struct {
	ZontId int `json:"ZontId"`
}
type ResponseData struct {
	DeviceTree []DeviceTree `json:"device_tree"`
}

func (m *Manager) GetZontData() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		deviceIDs, err := getDeviceId()
		if err != nil {
			log.Printf("Error get ZontID: %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		// deviceIDs := []int{36297}

		url := "https://zont-online.ru/api/load_data"
		now := time.Now()
		minTime := now.Add(-180 * time.Second)

		// Prepare the request body
		var requests []map[string]interface{}
		for _, deviceID := range deviceIDs {
			request := map[string]interface{}{
				"device_id":  deviceID,
				"data_types": []string{"gps", "events"},
				"maxtime":    now.Unix(),
				"mintime":    minTime.Unix(),
				"request_options": map[string]interface{}{
					"gps": map[string]interface{}{
						"include_last_before": true,
					},
				},
			}
			requests = append(requests, request)
		}

		// Prepare the request body
		data := map[string]interface{}{
			"requests": requests,
		}

		requestBody, err := json.Marshal(data)
		if err != nil {
			log.Fatal("Error marshaling request body:", err)
		}

		// Prepare the request
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
		if err != nil {
			log.Fatal("Error creating request:", err)
		}

		// Set request headers
		req.Header.Set("X-ZONT-Client", config.ZontClient)
		req.Header.Set("Content-Type", "application/json")

		// Set basic authentication
		req.SetBasicAuth(config.ZontUserName, config.ZontPassword)

		// Send the request
		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			log.Fatal("Error sending request:", err)
		}
		defer resp.Body.Close()

		// Read and decode the response body
		var result map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&result)
		if err != nil {
			log.Printf("Error decoding response body: %v", err)
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}
		m.jsonResponse(writer, http.StatusOK, result)
	}
}

func getDeviceId() ([]int, error) {
	url := "https://zont-online.ru/api/devices"

	// Prepare the request body
	data := map[string]interface{}{
		"load_io": true,
	}
	requestBody, err := json.Marshal(data)
	if err != nil {
		log.Fatal("Error marshaling request body:", err)
	}

	// Prepare the request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		log.Fatal("Error creating request:", err)
	}

	// Set request headers
	req.Header.Set("X-ZONT-Client", config.ZontClient)
	req.Header.Set("Content-Type", "application/json")

	// Set basic authentication
	req.SetBasicAuth(config.ZontUserName, config.ZontPassword)

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("Error sending request:", err)
	}
	defer resp.Body.Close()

	// Read and decode the response body
	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		log.Fatal("Error decoding response body:", err)
	}

	devices, ok := result["devices"].([]interface{})
	if !ok {
		log.Fatal("Error: 'devices' key not found or not an array")
	}

	var ids []int
	for _, device := range devices {
		deviceMap, ok := device.(map[string]interface{})
		if !ok {
			log.Fatal("Error: Device is not a valid map")
		}

		id, ok := deviceMap["id"].(float64)
		if !ok {
			log.Fatal("Error: 'id' field not found or not a number")
		}

		ids = append(ids, int(id))
	}
	return ids, nil
}
