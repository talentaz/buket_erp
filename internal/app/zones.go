package app

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
)

type ZonesGetResponse struct{}

// ZonesGet
// @Tags zones
// @Description zones get
// @Produce  json
// @Success 200 {object} ZonesGetResponse
// @Router /zones [get]
// @Security     ApiKeyAuth
func (m *Manager) ZonesGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		url := "https://buket-ug.ru/delivery/"

		// Fetch HTML content
		html, err := fetchHTML(url)
		if err != nil {
			log.Printf("Error fetching HTML: %v", err)
			m.jsonResponseError(writer, errors.New("error fetching HTML"), http.StatusInternalServerError)
			return
		}

		startFuncIndex := regexIndexOf(html, "sebDelivery.*load")
		if startFuncIndex == -1 {
			m.jsonResponseError(writer, errors.New("Function not found in HTML"), http.StatusInternalServerError)
			return
		}
		// Extract the data from the HTML
		startIndex := strings.Index(html[startFuncIndex:], "(") + startFuncIndex + 1
		endIndex := strings.Index(html[startIndex:], "sebekon_DP_PUBLIC_UNPOSSIBLE") + startIndex - 4
		data := html[startIndex:endIndex]

		// Replace single quotes with double quotes and convert to lowercase
		data = strings.ReplaceAll(data, "'", "\"")
		data = strings.ToLower(data)

		// Parse JSON
		parsedData, err := parseJSON(data)
		if err != nil {
			log.Printf("Error parsing JSON: %v", err)
			m.jsonResponseError(writer, errors.New("error parsing JSON"), http.StatusInternalServerError)
			return
		}

		// Extract and map delivery zones
		zones := extractDeliveryZones(parsedData)

		// Return the parsed data as a JSON response
		m.jsonResponse(writer, http.StatusOK, zones)
	}
}

// Fetch HTML content from a URL
func fetchHTML(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// Find the start index of a regex match
func regexIndexOf(input string, regex string) int {
	re := regexp.MustCompile(regex)
	matches := re.FindStringSubmatchIndex(input)

	if matches == nil {
		return -1
	}

	return matches[0] // PREG_OFFSET_CAPTURE returns start index at position 2
}

// Parse JSON from a string
func parseJSON(input string) (map[string]interface{}, error) {
	var data map[string]interface{}
	err := json.Unmarshal([]byte(input), &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// Extract and map delivery zones
func extractDeliveryZones(parsedData map[string]interface{}) []map[string]interface{} {
	zonesData, ok := parsedData["zones"].([]interface{})
	if !ok {
		return nil
	}

	var zones []map[string]interface{}
	for _, z := range zonesData {
		zone, ok := z.(map[string]interface{})
		if !ok {
			continue
		}

		zoneProps := zone["props"].(map[string]interface{})
		idStr, idOK := zone["id"].(string)
		if !idOK {
			idStr = "0" // Default value as a string
		}

		id, err := strconv.Atoi(idStr)
		if err != nil {
			id = 0 // Default value as an integer
		}
		priceStr, ok := zoneProps["price_fix"].(map[string]interface{})["value"].(string)
		if !ok {
			// Handle the case where the value is not a string
			// You can return an error or use a default value as needed
			priceStr = "0.0" // Default value
		}

		price, err := strconv.ParseFloat(priceStr, 64)
		if err != nil {
			price = 0.0 // Default value
		}
		zoneData := map[string]interface{}{
			"id":          id,
			"name":        zone["name"].(string),
			"sort":        zone["sort"].(string),
			"price":       price, // Use the parsed float64 value
			"priceForKm":  zoneProps["price_km"].(map[string]interface{})["value"].(string),
			"color":       zoneProps["zone_color"].(map[string]interface{})["value"].(string),
			"coordinates": zoneProps["zone_coords"].(map[string]interface{})["value"].(string),
		}

		zones = append(zones, zoneData)
	}

	return zones
}
