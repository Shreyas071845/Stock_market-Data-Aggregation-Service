package model

import "time"

type Candle struct {
	Symbol     string
	TradeDate  time.Time
	CandleTime time.Time

	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume int64
}
