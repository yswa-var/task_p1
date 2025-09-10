package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	if e := godotenv.Load(); e != nil {
		log.Println("no env found")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	storage := NewStorage()

	trading_symbols := []string{"BTCUSDT", "ETHUSDT", "ADAUSDT"}
	wsClient := NewWebSocketClient(storage, trading_symbols)

	go func() {
		for {
			if e := wsClient.Connect(); e != nil {
				log.Printf("Failed to connect to WebSocket: %v", e)
				continue
			}

			if err := wsClient.StartListening(); err != nil {
				log.Printf("WebSocket connection lost: %v", err)
				wsClient.Close()
				continue
			}
		}
	}()

	apiServer := NewAPIServer(storage)

	go func() {
		log.Printf("Starting API server on port %s", port)
		if e := apiServer.Start(port); e != nil {
			log.Fatalf("Failed to start API server: %v", e)
		}
	}()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)
	<-signalChan

	wsClient.Close()
}
