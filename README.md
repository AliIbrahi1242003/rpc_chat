# Go RPC Chat Application

A simple, real-time chat application built using Go's standard `net/rpc` package. This project demonstrates bidirectional communication between a central server and multiple clients using Remote Procedure Calls (RPC).

## Features

- **Real-time Messaging**: Instant message delivery to all connected clients.
- **Chat History**: New users receive the full chat history upon joining.
- **System Notifications**: Alerts when users join or leave the chat.
- **Bidirectional RPC**: 
  - Clients call the Server to join and send messages.
  - Server calls Clients to broadcast new messages.

## Prerequisites

- [Go](https://go.dev/dl/) (Golang) installed on your machine.

## Getting Started

### 1. Start the Server

The server listens on port `5000` by default.

```bash
go run server.go
```

### 2. Start a Client

Open a new terminal window. Run the client by specifying a **unique username** and a **unique callback port** (for the server to send messages back to this client).

Usage:
```bash
go run client.go <username> <callback-port>
```

Example (User "Ali"):
```bash
go run client.go ali 6001
```

### 3. Start Another Client

Open a third terminal window. Use a different username and a different port.

Example (User "Sara"):
```bash
go run client.go sara 6002
```

Now, messages typed in one client will appear in the other!

## Architecture

- **Server (`server.go`)**: 
  - Maintains a list of connected clients.
  - Stores chat history.
  - Exposes `ChatServer.Join` and `ChatServer.SendMessage` RPC methods.
  - Dials back to clients to invoke `ClientHandler.Receive`.

- **Client (`client.go`)**:
  - Starts a local RPC server to listen for incoming messages from the main server.
  - Connects to the main server to send messages.
  - Handles user input and displays incoming messages.

## Commands

- Type a message and press **Enter** to send.
- Type `/exit` to leave the chat.
