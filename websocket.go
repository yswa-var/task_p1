package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type WebSocketClient struct {
	storage *Storage
	conn    *websocket.Conn
	symbols []string
}

func NewWebSocketClient(storage *Storage, symbols []string) *WebSocketClient {
	return &WebSocketClient{
		storage: storage,
		symbols: symbols,
	}
}

func (ws *WebSocketClient) Connect() error {
	streams := make([]string, len(ws.symbols))
	for i, symbol := range ws.symbols {
		streams[i] = fmt.Sprintf("%s@trade", strings.ToLower(symbol))
	}

	ws_url := fmt.Sprintf("wss://stream.binance.com:9443/stream?streams=%s",
		strings.Join(streams, "/"))

	log.Printf("Connecting to Binance WebSocket: %s", ws_url)

	conn, _, err := websocket.DefaultDialer.Dial(ws_url, nil)
	if err != nil {
		return fmt.Errorf("failed to connect to WebSocket: %w", err)
	}

	ws.conn = conn
	log.Println("Successfully connected to Binance WebSocket")
	return nil
}

// startListening starts listening for WebSocket messages
func (ws *WebSocketClient) StartListening() error {
	if ws.conn == nil {
		return fmt.Errorf("WebSocket not connected")
	}

	for {
		_, message, err := ws.conn.ReadMessage()
		if err != nil {
			log.Printf("Error reading WebSocket message: %v", err)
			return err
		}

		if err := ws.processMessage(message); err != nil {
			log.Printf("Error processing message: %v", err)
			continue
		}
	}
}

// processMessage processes incoming WebSocket messages
func (ws *WebSocketClient) processMessage(message []byte) error {
	// Parse stream wrapper
	var stream_event struct {
		Stream string          `json:"stream"`
		Data   json.RawMessage `json:"data"`
	}

	err := json.Unmarshal(message, &stream_event)
	if err != nil {
		// try parsing as direct trade event
		return ws.processTradeEvent(message)
	}

	return ws.processTradeEvent(stream_event.Data)
}

// processTradeEvent processes trade events from binance
func (ws *WebSocketClient) processTradeEvent(data []byte) error {
	var trade_event BinanceTradeEvent
	if e := json.Unmarshal(data, &trade_event); e != nil {
		return fmt.Errorf("failed to unmarshal trade event: %w", e)
	}

	// skip if not a trade event
	if trade_event.EventType != "trade" {
		return nil
	}

	// convert to internal trade model
	trade, err := ws.convertToTrade(trade_event)
	if err != nil {
		return fmt.Errorf("failed to convert trade: %w", err)
	}

	// store trade data
	ws.storage.AddTrade(trade)

	return nil
}

// convertToTrade - converts binance trade event to internal trade model
func (ws *WebSocketClient) convertToTrade(event BinanceTradeEvent) (Trade, error) {
	price, e := strconv.ParseFloat(event.Price, 64)
	if e != nil {
		return Trade{}, fmt.Errorf("invalid price: %w", e)
	}

	quantity, err := strconv.ParseFloat(event.Quantity, 64)
	if err != nil {
		return Trade{}, fmt.Errorf("invalid quantity: %w", err)
	}

	return Trade{
		Symbol:    strings.ToUpper(event.Symbol),
		Price:     price,
		Quantity:  quantity,
		Timestamp: event.TradeTime,
		Time:      time.Unix(0, event.TradeTime*int64(time.Millisecond)),
	}, nil
}

// close closes the WebSocket connection
func (ws *WebSocketClient) Close() error {
	if ws.conn != nil {
		return ws.conn.Close()
	}
	return nil
}
