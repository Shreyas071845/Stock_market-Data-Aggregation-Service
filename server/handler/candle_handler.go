package handler

import (
	"fmt"
	"net/http"
	"time"

	"stock-server/server/model"
	"stock-server/server/repository"
	"stock-server/server/service"

	"github.com/gin-gonic/gin"
)

func GetCandles(c *gin.Context) {

	symbol := c.Query("symbol")
	timeframe := c.Query("timeframe")
	fmt.Println("TIMEFRAME RECEIVED =", timeframe)
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	if symbol == "" ||
		timeframe == "" ||
		startDate == "" ||
		endDate == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "missing required parameters",
		})
		return
	}

	start, err := time.Parse(
		"2006-01-02 15:04:05",
		startDate,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid start_date",
		})
		return
	}

	end, err := time.Parse(
		"2006-01-02 15:04:05",
		endDate,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid end_date",
		})
		return
	}

	validTimeframes := map[string]bool{
		"1m":  true,
		"5m":  true,
		"15m": true,
		"30m": true,
		"1h":  true,
		"1d":  true,
	}

	if !validTimeframes[timeframe] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "unsupported timeframe",
		})
		return
	}

	candles, err := service.GetCandlesInRange(
		repository.DB,
		symbol,
		timeframe,
		start,
		end,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	if len(candles) == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "symbol not found or no data available",
		})
		return
	}

	var responseCandles []model.CandleResponse

	for _, candle := range candles {

		responseCandles = append(
			responseCandles,
			model.CandleResponse{
				Datetime: candle.CandleTime.Format(time.RFC3339),
				Open:     candle.Open,
				High:     candle.High,
				Low:      candle.Low,
				Close:    candle.Close,
				Volume:   candle.Volume,
			},
		)
	}

	response := model.ApiResponse{
		Symbol:    symbol,
		Timeframe: timeframe,
		Candles:   responseCandles,
		Count:     len(responseCandles),
	}

	c.JSON(http.StatusOK, response)

}
