package service

import (
	"stock-server/server/model"
	"stock-server/server/repository"
	"time"

	"github.com/gocql/gocql"
)

func GetCandlesInRange(
	session *gocql.Session,
	symbol string,
	timeframe string,
	start time.Time,
	end time.Time,
) ([]model.Candle, error) {

	var allCandles []model.Candle

	currentDate := start

	for !currentDate.After(end) {

		tradeDate := currentDate.Format("2006-01-02")

		candles, err := repository.GetCandles(
			session,
			symbol,
			tradeDate,
		)

		if err != nil {
			return nil, err
		}

		allCandles = append(allCandles, candles...)

		currentDate = currentDate.AddDate(0, 0, 1)
	}

	aggregated := AggregateCandles(
		allCandles,
		timeframe,
	)

	return aggregated, nil
}
