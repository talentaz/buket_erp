package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
)

func TestZones(t *testing.T) {
	response, err := http.Get("https://buket-ug.ru/delivery/")

	//m.jsonResponseError(writer, errors.New("error get order"), http.StatusInternalServerError)
	//return

	body, err := io.ReadAll(response.Body)
	if err != nil {
		log.Errorf("err read body %v", err)
		return
	}

	data := string(body)
	//fmt.Println(data)
	r, _ := regexp.Compile("sebDelivery.*load")
	submatchIndex := r.FindStringSubmatchIndex(data)
	if len(submatchIndex) != 2 {

	}

	end := strings.Index(data, "sebekon_DP_PUBLIC_UNPOSSIBLE")

	//fmt.Println(start)
	//fmt.Println(end)

	//match, _ := regexp.MatchString("sebDelivery.*load", data)
	//fmt.Println(match)
	start := submatchIndex[1]

	fmt.Println(data[start+1 : end-4])
	coordinates := data[start+1 : end-4]

	coordinates = strings.ReplaceAll(coordinates, "'", "\"")
	fmt.Println(coordinates)

	var resp *json.RawMessage
	if err := json.Unmarshal([]byte(coordinates), &resp); err != nil {
		log.Errorf("err unmarshal zones %v", err)
		//m.jsonResponseError(writer, errors.New("error get zones "), http.StatusInternalServerError)
		//return
	}

	fmt.Println(resp)

	//fmt.Println(data[start : end+1])
}
