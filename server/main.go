package main

import (
	"log"

	"stock-server/server/handler"
	"stock-server/server/repository"

	"github.com/gin-gonic/gin"
)

func main() {

	err := repository.Connect()
	if err != nil {
		log.Fatal(err)
	}

	defer repository.DB.Close()

	r := gin.Default()

	r.GET(
		"/api/v1/candles",
		handler.GetCandles,
	)

	r.Run(":8080")
}
