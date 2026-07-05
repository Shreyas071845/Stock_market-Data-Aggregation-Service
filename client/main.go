package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Candle struct {
	Datetime string  `json:"datetime"`
	Open     float64 `json:"open"`
	High     float64 `json:"high"`
	Low      float64 `json:"low"`
	Close    float64 `json:"close"`
	Volume   int64   `json:"volume"`
}

type Response struct {
	Symbol    string   `json:"symbol"`
	Timeframe string   `json:"timeframe"`
	Candles   []Candle `json:"candles"`
	Count     int      `json:"count"`
}

func main() {

	url := "http://localhost:8080/api/v1/candles" +
		"?symbol=TCS" +
		"&timeframe=1m" +
		"&start_date=2026-01-01%2009:15:00" +
		"&end_date=2026-01-05%2015:30:00"

	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Println("Request Failed")
		return
	}

	var result Response

	err = json.Unmarshal(body, &result)
	if err != nil {
		panic(err)
	}

	fmt.Println("=== Fetched Candle Data ===")
	fmt.Printf(
		"Symbol: %s | Timeframe: %s | Total Candles: %d\n\n",
		result.Symbol,
		result.Timeframe,
		result.Count,
	)

	for i, candle := range result.Candles {

		if i >= 10 {
			break
		}

		fmt.Printf(
			"%s | O: %.2f | H: %.2f | L: %.2f | C: %.2f | V: %d\n",
			candle.Datetime,
			candle.Open,
			candle.High,
			candle.Low,
			candle.Close,
			candle.Volume,
		)
	}

	fmt.Println("===========================")
}
