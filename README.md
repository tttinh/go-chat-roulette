# Go Chat Roulette

A simple anonymous chat roulette application built with Go and WebSockets. Connect with random strangers and chat in real-time!

## Features

- 🎲 **Random Pairing**: Automatically matches users in pairs
- 💬 **Real-time Chat**: WebSocket-based messaging for instant communication
- 🌐 **Web Interface**: Simple, clean web UI for easy access
- ⚡ **Lightweight**: Minimal dependencies, fast and efficient

## Requirements

- Go 1.25.0 or later
- A modern web browser with WebSocket support

## Installation

1. Clone the repository:
```bash
git clone https://github.com/tinhtt/go-chat-roulette.git
cd go-chat-roulette
```

2. Install dependencies:
```bash
go mod download
```

3. Build the application:
```bash
go build -o chat-roulette main.go
```

## Usage

1. Start the server:
```bash
go run main.go
```

Or if you built the binary:
```bash
./chat-roulette
```

2. Open your web browser and navigate to:
```
http://localhost:4000
```

3. Open multiple browser tabs/windows to test the pairing functionality. When you connect:
   - If no one else is waiting, you'll see "waiting for a partner..."
   - When another user connects, both users will see "Found one! Say hi."
   - Start chatting! Messages are relayed between the two matched users.

## How It Works

The application uses a simple matching algorithm:

1. When a client connects via WebSocket, they enter a matching queue
2. If another client is already waiting, the two are immediately paired
3. If no one is waiting, the new client waits for the next connection
4. Once paired, messages are bidirectionally relayed between the two clients
5. When either client disconnects, both connections are closed

## Project Structure

```
go-chat-roulette/
├── main.go              # Application entry point
├── internal/
│   ├── chat.go         # Chat matching and message relay logic
│   └── http.go         # HTTP server and WebSocket handlers
├── static/
│   └── index.html      # Web client interface
└── go.mod              # Go module dependencies
```

## Architecture

- **HTTP Server**: Serves the web interface and handles WebSocket upgrades
- **Matching System**: Uses Go channels to queue and match clients
- **Message Relay**: Bidirectional message forwarding between paired clients
- **WebSocket**: Real-time communication using the Gorilla WebSocket library

## Dependencies

- [gorilla/websocket](https://github.com/gorilla/websocket) - WebSocket implementation

## License

This project is open source and available under the MIT License.
