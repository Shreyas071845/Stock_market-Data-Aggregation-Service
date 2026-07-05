package repository

import (
	"stock-server/server/model"

	"github.com/gocql/gocql"
)

func GetCandles(
	session *gocql.Session,
	symbol string,
	tradeDate string,
) ([]model.Candle, error) {

	query := `
	SELECT symbol, trade_date, candle_time,
	       open, high, low, close, volume
	FROM stock_candles
	WHERE symbol = ?
	AND trade_date = ?
	`

	iter := session.Query(
		query,
		symbol,
		tradeDate,
	).Iter()

	var candles []model.Candle

	var candle model.Candle

	for iter.Scan(
		&candle.Symbol,
		&candle.TradeDate,
		&candle.CandleTime,
		&candle.Open,
		&candle.High,
		&candle.Low,
		&candle.Close,
		&candle.Volume,
	) {
		candles = append(candles, candle)
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}

	return candles, nil
}
