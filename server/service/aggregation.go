package service

import (
	"sort"
	"stock-server/server/model"
	"time"
)

func AggregateCandles(
	candles []model.Candle,
	timeframe string,
) []model.Candle {

	bucketMap := make(map[time.Time][]model.Candle)

	for _, candle := range candles {

		bucketTime := getBucketTime(
			candle.CandleTime,
			timeframe,
		)

		bucketMap[bucketTime] = append(
			bucketMap[bucketTime],
			candle,
		)
	}

	var aggregated []model.Candle

	for bucketTime, bucketCandles := range bucketMap {

		if len(bucketCandles) == 0 {
			continue
		}

		agg := model.Candle{
			Symbol:     bucketCandles[0].Symbol,
			TradeDate:  bucketCandles[0].TradeDate,
			CandleTime: bucketTime,

			Open:   bucketCandles[0].Open,
			High:   bucketCandles[0].High,
			Low:    bucketCandles[0].Low,
			Close:  bucketCandles[len(bucketCandles)-1].Close,
			Volume: 0,
		}

		for _, candle := range bucketCandles {

			if candle.High > agg.High {
				agg.High = candle.High
			}

			if candle.Low < agg.Low {
				agg.Low = candle.Low
			}

			agg.Volume += candle.Volume
		}

		aggregated = append(
			aggregated,
			agg,
		)
	}
	sort.Slice(aggregated, func(i, j int) bool {
		return aggregated[i].CandleTime.Before(
			aggregated[j].CandleTime,
		)
	})

	return aggregated
}

func getBucketTime(
	t time.Time,
	timeframe string,
) time.Time {

	switch timeframe {

	case "1m":
		return t

	case "5m":

		minute := (t.Minute() / 5) * 5

		return time.Date(
			t.Year(),
			t.Month(),
			t.Day(),
			t.Hour(),
			minute,
			0,
			0,
			t.Location(),
		)

	case "15m":

		minute := (t.Minute() / 15) * 15

		return time.Date(
			t.Year(),
			t.Month(),
			t.Day(),
			t.Hour(),
			minute,
			0,
			0,
			t.Location(),
		)

	case "30m":

		minute := (t.Minute() / 30) * 30

		return time.Date(
			t.Year(),
			t.Month(),
			t.Day(),
			t.Hour(),
			minute,
			0,
			0,
			t.Location(),
		)

	case "1h":

		return time.Date(
			t.Year(),
			t.Month(),
			t.Day(),
			t.Hour(),
			0,
			0,
			0,
			t.Location(),
		)

	case "1d":
		return time.Date(
			t.Year(),
			t.Month(),
			t.Day(),
			0,
			0,
			0,
			0,
			t.Location(),
		)

	default:
		return t

	}
}
