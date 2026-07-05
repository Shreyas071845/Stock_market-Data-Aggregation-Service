# Stock Market Data Aggregation Service

## Overview

This project is a RESTful service built using Go and Apache Cassandra that reads 1-minute stock market candle data and returns aggregated OHLCV (Open, High, Low, Close, Volume) candlestick data for multiple timeframes.

Supported timeframes:

* 1m (1 Minute)
* 5m (5 Minutes)
* 15m (15 Minutes)
* 30m (30 Minutes)
* 1h (1 Hour)
* 1d (1 Day)

The project also includes a backend client application that consumes the API and displays the aggregated candle data in a readable console format.

---

# Project Structure

```text
submission/
│
├── server/
│   ├── main.go
│   ├── handler/
│   ├── service/
│   ├── repository/
│   ├── model/
│   └── ingestion/
│
├── client/
│   └── main.go
│
├── schema.cql
│
├── go.mod
├── go.sum
│
└── README.md
```

---

# Prerequisites

* Go 1.25+
* Docker Desktop
* Apache Cassandra (running via Docker)
* CSV dataset (`stock_data.csv`)

---

# Setup and Installation Instructions

## 1. Pull Cassandra Docker Image

```bash
docker pull cassandra:latest
```

## 2. Run Cassandra Container

```bash
docker run -d --name my-cassandra -p 9042:9042 cassandra:latest
```

Verify container status:

```bash
docker ps
```

Expected output should show the `my-cassandra` container in the **Up** state.

---

## 3. Connect to Cassandra

```bash
docker exec -it my-cassandra cqlsh
```

---

# Create Keyspace and Table

Execute the commands present in `schema.cql`.

Alternatively, copy and execute the CQL statements manually from the schema file.

Exit Cassandra after schema creation:

```sql
EXIT;
```

---

# Project Execution Flow

1. Start Cassandra Docker container.
2. Create the keyspace and table using `schema.cql`.
3. Run the data ingestion script to load CSV data into Cassandra.
4. Start the API service.
5. Test the API using Postman or cURL.
6. Run the client application to consume the API.

---

# How to Run the Data Ingestion Script

Place the provided CSV file (`stock_data.csv`) in the project root directory.

Install dependencies:

```bash
go mod tidy
```

Run the ingestion script:

```bash
go run ./server/ingestion
```

Expected Output:

```text
Connected to Cassandra
Inserted <number_of_records> records
```

This is a one-time activity used to load the stock data into Cassandra.

---

# How to Start the Service

Start the API server:

```bash
go run ./server
```

Expected Output:

```text
Connected to Cassandra
Listening and serving HTTP on :8080
```

The API will be available at:

```text
http://localhost:8080
```

---

# API Endpoint

## GET /api/v1/candles

### Query Parameters

| Parameter  | Required | Description           |
| ---------- | -------- | --------------------- |
| symbol     | Yes      | Stock ticker symbol   |
| timeframe  | Yes      | Aggregation timeframe |
| start_date | Yes      | Start datetime        |
| end_date   | Yes      | End datetime          |

### Supported Timeframes

```text
1m
5m
15m
30m
1h
1d
```

---

# Sample cURL Request

```bash
curl "http://localhost:8080/api/v1/candles?symbol=TCS&timeframe=5m&start_date=2026-01-01%2009:15:00&end_date=2026-01-05%2015:30:00"
```

---

# Sample HTTP Request

```http
GET /api/v1/candles?symbol=TCS&timeframe=5m&start_date=2026-01-01%2009:15:00&end_date=2026-01-05%2015:30:00
```

---

# Sample Response

```json
{
  "symbol": "TCS",
  "timeframe": "5m",
  "candles": [
    {
      "datetime": "2026-01-01T09:15:00Z",
      "open": 3215,
      "high": 3225.3,
      "low": 3208.3,
      "close": 3223.3,
      "volume": 156747
    }
  ],
  "count": 225
}
```

---

# Error Handling

The service returns meaningful error messages for invalid requests.

### Missing Parameters

```json
{
  "error": "missing required parameters"
}
```

### Invalid Start Date

```json
{
  "error": "invalid start_date"
}
```

### Invalid End Date

```json
{
  "error": "invalid end_date"
}
```

### Unsupported Timeframe

```json
{
  "error": "unsupported timeframe"
}
```

### Symbol Not Found

```json
{
  "error": "symbol not found or no data available"
}
```

---

# How to Run the Client Application

Ensure the API service is already running.

Open a new terminal and run:

```bash
go run ./client
```

Expected Output:

```text
=== Fetched Candle Data ===

Symbol: TCS | Timeframe: 1m | Total Candles: 1125

2026-01-01T09:15:00Z | O: 3215.00 | H: 3220.80 | L: 3208.30 | C: 3216.00 | V: 89490

===========================
```

---

# Aggregation Logic

The aggregation follows standard OHLCV rules.

### Open

First open value in the aggregation window.

### High

Maximum high value across all candles in the aggregation window.

### Low

Minimum low value across all candles in the aggregation window.

### Close

Last close value in the aggregation window.

### Volume

Sum of all volume values within the aggregation window.

---

# Design Decisions and Assumptions

1. Apache Cassandra is used as the primary datastore for time-series candle data.
2. Data is stored using `(symbol, trade_date)` as the partition key and `candle_time` as the clustering key.
3. This schema is optimized for querying candle data by symbol and trading day.
4. Aggregation is performed in the service layer to maintain separation of concerns.
5. Repository layer is responsible only for Cassandra data access operations.
6. Input validation is performed at the API layer before processing requests.
7. The provided dataset contains 1-minute candle data which serves as the source for all higher timeframe aggregations.
8. Cassandra is deployed locally using Docker for simplified setup and testing.
9. The backend client communicates with the service using HTTP and parses JSON responses.
10. Only available trading data is aggregated. Missing trading days (e.g., weekends or holidays) do not generate empty candles.

---

# Technologies Used

* Go (Golang)
* Apache Cassandra
* Docker
* Gin Web Framework
* gocql Cassandra Driver

---

# Author

Shreyas Bhat
