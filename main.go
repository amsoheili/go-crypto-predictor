package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

var OHLC_PROVIDER_API_URL = "https://apiv2.nobitex.ir/market/udf/history"

type PredictCryptoPayloadModel struct {
	Crypto              string `json:"crypto"`
	PreviousHoursNumber int    `json:previousHoursNumber`
	FutureHours         int    `json:futureHours`
}

type CandlesResponseModel struct {
	Status    string    `json:"s"`
	Timestamp []int64   `json:"t"`
	Open      []float32 `json:"o"`
	High      []float32 `json:"h"`
	Low       []float32 `json:"l"`
	Close     []float32 `json:"c"`
	Volume    []float32 `json:"v"`
}

// inputs:
// crypto name
// last n -> number of last hours to get the data
// following n -> what happens in the comming n hours
func main() {
	http.HandleFunc("/predict", predictCryptoPriceHandler)
	http.ListenAndServe(":8585", nil)
}

func predictCryptoPriceHandler(w http.ResponseWriter, r *http.Request) {
	var body PredictCryptoPayloadModel
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "there was an error while parsing the payload", http.StatusBadRequest)
		return
	}
	var calculatedFrom = time.Now().Add(time.Duration(-body.PreviousHoursNumber) * time.Hour).Unix()
	symbolCandleResponse, err := http.Get(generateGetDataUrl(body.Crypto, "60", strconv.FormatInt(calculatedFrom, 10), strconv.FormatInt(time.Now().Unix(), 10)))
	if err != nil {
		http.Error(w, "Third party api did not respond", http.StatusBadRequest)
		return
	}
	var candlesData CandlesResponseModel
	if err := json.NewDecoder(symbolCandleResponse.Body).Decode(&candlesData); err != nil {
		fmt.Println(err)
		http.Error(w, "Error happened while getting the candles", http.StatusServiceUnavailable)
		return
	}
	fmt.Println(candlesData)
}

func generateGetDataUrl(symbol string, resolution string, from string, to string) string {
	parsedUrl, _ := url.Parse(OHLC_PROVIDER_API_URL)
	q := parsedUrl.Query()
	q.Set("symbol", symbol)
	q.Set("resolution", resolution)
	q.Set("from", from)
	q.Set("to", to)
	parsedUrl.RawQuery = q.Encode()
	fmt.Println(parsedUrl.String())
	return parsedUrl.String()
}
