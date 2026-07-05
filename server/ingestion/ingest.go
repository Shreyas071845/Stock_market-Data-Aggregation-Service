package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"

	"stock-server/server/repository"
)

func main() {

	file, err := os.Open("stock_data.csv")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}

	fmt.Println("Total Records:", len(records)-1)
	fmt.Println("Header:", records[0])
	fmt.Println("First Row:", records[1])

	err = repository.Connect()
	if err != nil {
		panic(err)
	}

	defer repository.DB.Close()

	inserted := 0

	for i := 1; i < len(records); i++ {

		record := records[i]

		symbol := record[0]

		candleTime, err := time.Parse(
			"2006-01-02 15:04:05",
			record[1],
		)
		if err != nil {
			fmt.Println("Parse Error:", err)
			continue
		}

		tradeDate := candleTime.Format("2006-01-02")

		open, _ := strconv.ParseFloat(record[2], 64)
		high, _ := strconv.ParseFloat(record[3], 64)
		low, _ := strconv.ParseFloat(record[4], 64)
		closePrice, _ := strconv.ParseFloat(record[5], 64)
		volume, _ := strconv.ParseInt(record[6], 10, 64)

		err = repository.DB.Query(
			`INSERT INTO stock_candles
	(symbol, trade_date, candle_time, open, high, low, close, volume)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			symbol,
			tradeDate,
			candleTime,
			open,
			high,
			low,
			closePrice,
			volume,
		).Exec()

		if err != nil {
			fmt.Println("Insert Error:", err)
			continue
		}

		inserted++
	}

	fmt.Printf("Inserted %d records\n", inserted)
}
