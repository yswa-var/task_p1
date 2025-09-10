real-time Binance data -> Go -> API

build and run
```
go mod tidy
go build -o binance-service .
./binance-service
```

http://localhost:8080
```
# health check
curl http://localhost:8080/health  

# trades
curl "http://localhost:8080/trades?symbol=BTCUSDT&limit=10"  

# candles
curl "http://localhost:8080/candles?symbol=BTCUSDT&interval=5m"
```

- no api key needed (public stream)
- only last 1000 trades & 500 candles kept in memory
- reconnects if websocket dies
- resets every time you restart

