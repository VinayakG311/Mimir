package main

import (
	"log"

	"github.com/gorilla/websocket"
)

const chatbotWSURL = "ws://localhost:8765"

// Opens a websocket connection to the Python chatbot
func connectChatbot() (*websocket.Conn, error) {
	conn, _, err := websocket.DefaultDialer.Dial(chatbotWSURL, nil)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

// Sends a user message to the chatbot
func sendChatbotMessage(conn *websocket.Conn, msg string) error {
	return conn.WriteMessage(websocket.TextMessage, []byte(msg))
}

// Reads chatbot responses (streamed)
func readChatbotMessages(conn *websocket.Conn, onChunk func(string)) {
	go func() {
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				log.Println("chatbot read error:", err)
				return
			}
			onChunk(string(message))
		}
	}()
}
