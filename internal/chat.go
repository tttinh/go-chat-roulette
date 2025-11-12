package internal

import (
	"fmt"
	"log/slog"

	"github.com/gorilla/websocket"
)

var availableClient = make(chan *Client)

type Client struct {
	conn *websocket.Conn
}

// Match matches two clients together. The newly connected client will me matched
// with the previous client if there is one. Otherwise, it will be added to the queue
// waiting for another client to come.
func Match(conn *websocket.Conn) {
	conn.WriteMessage(websocket.TextMessage, []byte("waiting for a partner..."))
	newClient := &Client{conn}
	select {
	case availableClient <- newClient:
	case previousClient := <-availableClient:
		go Connect(previousClient, newClient)
	}
}

// Connect sends welcome messages to both clients and starts 2 go routines to
// tranfer data between them.
func Connect(a, b *Client) {
	welcomeMsg := []byte("Found one! Say hi.")
	a.conn.WriteMessage(websocket.TextMessage, welcomeMsg)
	b.conn.WriteMessage(websocket.TextMessage, welcomeMsg)

	ec := make(chan error)
	go Chat(a, b, ec)
	go Chat(b, a, ec)

	// Block here and log the error if there is one.
	if err := <-ec; err != nil {
		slog.Error("chat error!", "error", err)
	}

	// Close both connections.
	a.conn.Close()
	b.conn.Close()
}

// Chat starts a infinite loop to read messages from a and send it to b.
// If there is any error, put it to the error channel and break the loop.
func Chat(a, b *Client, ec chan<- error) {
	for {
		mt, m, err := a.conn.ReadMessage()
		if err != nil {
			ec <- fmt.Errorf("failed to read messages from a: %w", err)
			break
		}

		err = a.conn.WriteMessage(mt, m)
		if err != nil {
			ec <- fmt.Errorf("failed to selft write: %w", err)
			break
		}
		err = b.conn.WriteMessage(mt, m)
		if err != nil {
			ec <- fmt.Errorf("failed to write messages to b: %w", err)
			break
		}
	}
}
