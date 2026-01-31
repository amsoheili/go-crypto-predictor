package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

var OHLC_PROVIDER_API_URL = "https://apiv2.nobitex.ir/market/udf/history"

var AI_ENDPOINT = "https://arvancloudai.ir/gateway/models/GPT-5/MsOXU9hZCbeqWrGz4nmg0SGqb4y-qBYzbtjq_h7_-9_Gl57EKyC_Wkx0TmYZlSOE_Zke2wj8ROeOp_PHRPZpNKEPtqShED6roob2p_JjoekfdpQ6OR1Xab8hw-r4kZpdzpIgj-GnyKzuDpgUGXR3gUVJsivrXD2xfK8ZWyFgk_DCeueSYp5XhI_a0-NvLo9KCyuhdt2DqOg4YFVyuu3pMV_JpJvgcwagKjQIRl8k-YE/v1/chat/completions"

var AI_SECRET_KEY = "874497e9-b814-5328-8010-c3fac3a3514a"

var AI_MODEL = "GPT-5"

var AI_MAX_TOKENS = 3000

var AI_TEMPERATURE = 0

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

type AIResponseModel struct {
	Choices AIResponseChoiceModel `json:"choices"`
}

type AIResponseChoiceModel struct {
	Message AIMessageModel `json:"message"`
}

type AIMessageModel struct {
	Content string `json:"content"`
	Role    string `json:"role"`
}

type AIRequestPayloadModel struct {
	Model       string           `json:"model"`
	Messages    []AIMessageModel `json:"messages"`
	MaxTokens   int32            `json:"max_tokens"`
	Temperature float32          `json:"temperature"`
}

type ChatCompletionResponse struct {
	ID                  string               `json:"id"`
	Object              string               `json:"object"`
	Created             int64                `json:"created"`
	Model               string               `json:"model"`
	SystemFingerprint   *string              `json:"system_fingerprint"`
	Choices             []Choice             `json:"choices"`
	PromptFilterResults []PromptFilterResult `json:"prompt_filter_results"`
	Usage               Usage                `json:"usage"`
}

type Choice struct {
	Index                int                  `json:"index"`
	FinishReason         string               `json:"finish_reason"`
	Logprobs             any                  `json:"logprobs"`
	Message              Message              `json:"message"`
	ContentFilterResults ContentFilterResults `json:"content_filter_results"`
}

type ContentFilterResults struct {
	Hate                  FilterSeverity  `json:"hate"`
	SelfHarm              FilterSeverity  `json:"self_harm"`
	Sexual                FilterSeverity  `json:"sexual"`
	Violence              FilterSeverity  `json:"violence"`
	ProtectedMaterialCode FilterDetected  `json:"protected_material_code"`
	ProtectedMaterialText FilterDetected  `json:"protected_material_text"`
	Jailbreak             *FilterDetected `json:"jailbreak,omitempty"`
}
type FilterSeverity struct {
	Filtered bool   `json:"filtered"`
	Severity string `json:"severity"`
}

type FilterDetected struct {
	Filtered bool `json:"filtered"`
	Detected bool `json:"detected"`
}

type Message struct {
	Role        string  `json:"role"`
	Content     string  `json:"content"`
	Refusal     *string `json:"refusal"`
	Annotations []any   `json:"annotations"`
}

type PromptFilterResult struct {
	PromptIndex          int                  `json:"prompt_index"`
	ContentFilterResults ContentFilterResults `json:"content_filter_results"`
}

type Usage struct {
	PromptTokens        int                    `json:"prompt_tokens"`
	CompletionTokens    int                    `json:"completion_tokens"`
	TotalTokens         int                    `json:"total_tokens"`
	PromptTokensDetails TokenDetails           `json:"prompt_tokens_details"`
	CompletionDetails   CompletionTokenDetails `json:"completion_tokens_details"`
}

type TokenDetails struct {
	AudioTokens  int `json:"audio_tokens"`
	CachedTokens int `json:"cached_tokens"`
}

type CompletionTokenDetails struct {
	AcceptedPredictionTokens int `json:"accepted_prediction_tokens"`
	RejectedPredictionTokens int `json:"rejected_prediction_tokens"`
	AudioTokens              int `json:"audio_tokens"`
	ReasoningTokens          int `json:"reasoning_tokens"`
}

type OHLCModel struct {
	Open  float32 `json:"open"`
	High  float32 `json:"high"`
	Low   float32 `json:"low"`
	Close float32 `json:"close"`
}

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
		fmt.Println("Third party api did not respond", http.StatusBadRequest)
		return
	}
	var candlesData CandlesResponseModel
	if err := json.NewDecoder(symbolCandleResponse.Body).Decode(&candlesData); err != nil {
		fmt.Println(err)
		http.Error(w, "Error happened while getting the candles", http.StatusServiceUnavailable)
		return
	}

	var reqMessage []AIMessageModel = []AIMessageModel{
		{
			Role:    "user",
			Content: generateAiPrompt(body.Crypto, createOHLCCandlesList(candlesData, body.PreviousHoursNumber), body.FutureHours),
		},
	}

	var requestBody = AIRequestPayloadModel{
		Model:       AI_MODEL,
		MaxTokens:   int32(AI_MAX_TOKENS),
		Temperature: float32(AI_TEMPERATURE),
		Messages:    reqMessage,
	}

	promptPayload, err := json.Marshal(requestBody)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	fmt.Println(requestBody.Messages[0].Role, requestBody.Messages[0].Content)
	req, _ := http.NewRequest("POST", AI_ENDPOINT, bytes.NewBuffer(promptPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "apikey "+AI_SECRET_KEY)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer resp.Body.Close()
	var promptResponseModel ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&promptResponseModel); err != nil {
		fmt.Println(err.Error())
		return
	}
	marshalledResponse, err := json.Marshal(promptResponseModel.Choices[0].Message.Content)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	w.Write(marshalledResponse)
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

func createOHLCCandlesList(candlesData CandlesResponseModel, count int) []OHLCModel {
	var OHLCList []OHLCModel
	for i := 0; i < count; i++ {
		OHLCList = append(OHLCList, OHLCModel{
			Open:  candlesData.Open[i],
			High:  candlesData.High[i],
			Low:   candlesData.Low[i],
			Close: candlesData.Close[i],
		})
	}
	return OHLCList
}

func generateAiPrompt(symbol string, candlesData []OHLCModel, futureHours int) string {
	var prompt = "Answer my questions with great certainty and only yes or no at the begining and the reason at next lines:\n"
	prompt += "This is the last hourly candles of " + symbol + "\n"

	var currentHour = getCurrentTime().Hour()
	for i := 0; i < len(candlesData); i++ {
		prompt += fmt.Sprint("Time: ", currentHour-len(candlesData)+i+1, " Open: ", candlesData[i].Open, " High: ", candlesData[i].High, " Close: ", candlesData[i].Close, " Low: ", candlesData[i].Low, "\n")
	}

	prompt += fmt.Sprint("Do you think it is a good idea to buy now in order to make profit in the next ", futureHours, " hours?\n")
	return prompt
}

func getCurrentTime() time.Time {
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		fmt.Println("Error loading location:", err)
		return time.Now()
	}
	return time.Now().In(loc)
}
