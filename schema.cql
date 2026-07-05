CREATE KEYSPACE stock_keyspace
WITH replication = {
    'class':'SimpleStrategy',
    'replication_factor':1
};

USE stock_keyspace;

CREATE TABLE stock_candles (
    symbol text,
    trade_date date,
    candle_time timestamp,
    open double,
    high double,
    low double,
    close double,
    volume bigint,
    PRIMARY KEY ((symbol, trade_date), candle_time)
) WITH CLUSTERING ORDER BY (candle_time ASC);