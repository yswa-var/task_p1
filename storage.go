package main

import (
	"sort"
	"sync"
)

// Storage handles in-memory data storage
type Storage struct {
	trades  map[string][]Trade  // symbol -> trades
	candles map[string][]Candle // symbol -> candles
	mu      sync.RWMutex
}

/*
NewStorage creates a new storage instance
*/
func NewStorage() *Storage {
	return &Storage{
		trades:  make(map[string][]Trade),
		candles: make(map[string][]Candle),
	}
}

// AddTrade: adds a trade to storage
func (s *Storage) AddTrade(trade Trade) {
	s.mu.Lock()
	defer s.mu.Unlock()

	symbol := trade.Symbol
	s.trades[symbol] = append(s.trades[symbol], trade)

	// Keep only last 1000 trades per symbol
	if len(s.trades[symbol]) > 1000 {
		s.trades[symbol] = s.trades[symbol][len(s.trades[symbol])-1000:]
	}

	// Generate candle data from trade
	s.updateCandles(trade)
}

// GetTrades returns trades for a symbol within time range
func (s *Storage) GetTrades(symbol string, fromTime, toTime int64, limit int) []Trade {
	s.mu.RLock()
	defer s.mu.RUnlock()

	trades, exists := s.trades[symbol]
	if !exists {
		return []Trade{}
	}

	result := make([]Trade, 0)
	for _, trade := range trades {
		if trade.Timestamp >= fromTime && trade.Timestamp <= toTime {
			result = append(result, trade)
		}
	}

	// Sort by timestamp
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp < result[j].Timestamp
	})

	// Apply limit if specified
	if limit > 0 && len(result) > limit {
		result = result[len(result)-limit:]
	}

	return result
}

// GetCandles returns candles for a symbol within time range
func (s *Storage) GetCandles(symbol, interval string, fromTime, toTime int64) []Candle {
	s.mu.RLock()
	defer s.mu.RUnlock()

	candles, exists := s.candles[symbol]
	if !exists {
		return []Candle{}
	}

	var result []Candle
	for _, candle := range candles {
		if candle.Interval == interval &&
			candle.Timestamp >= fromTime &&
			candle.Timestamp <= toTime {
			result = append(result, candle)
		}
	}

	// Sort by timestamp
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp < result[j].Timestamp
	})

	return result
}

// updateCandles generates/updates candles from trades
func (s *Storage) updateCandles(trade Trade) {
	intervals := map[string]int64{
		"1m":  60 * 1000,
		"5m":  5 * 60 * 1000,
		"15m": 15 * 60 * 1000,
		"1h":  60 * 60 * 1000,
	}

	for interval, duration := range intervals {
		candle_time := (trade.Timestamp / duration) * duration

		// Find existing candle or create new one
		candle_index := -1
		candles := s.candles[trade.Symbol]

		for i, candle := range candles {
			if candle.Interval == interval && candle.Timestamp == candle_time {
				candle_index = i
				break
			}
		}

		if candle_index == -1 {
			// Create new candle
			new_candle := Candle{
				Symbol:    trade.Symbol,
				Interval:  interval,
				Timestamp: candle_time,
				Open:      trade.Price,
				High:      trade.Price,
				Low:       trade.Price,
				Close:     trade.Price,
				Volume:    trade.Quantity,
			}
			s.candles[trade.Symbol] = append(s.candles[trade.Symbol], new_candle)
		} else {
			// Update existing candle
			candle := &s.candles[trade.Symbol][candle_index]
			if trade.Price > candle.High {
				candle.High = trade.Price
			}
			if trade.Price < candle.Low {
				candle.Low = trade.Price
			}
			candle.Close = trade.Price
			candle.Volume += trade.Quantity
		}
	}

	// Keep only last 500 candles per symbol
	if len(s.candles[trade.Symbol]) > 500 {
		s.candles[trade.Symbol] = s.candles[trade.Symbol][len(s.candles[trade.Symbol])-500:]
	}
}
