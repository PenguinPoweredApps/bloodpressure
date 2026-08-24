A Go-based gRPC client-server application for recording and managing daily blood pressure and heart rate readings into a thread-safe CSV file.

# gRPC Blood Pressure Recorder

A simple, thread-safe Go application that uses gRPC to record daily blood pressure and heart rate readings. The system consists of a gRPC server that safely handles concurrent writes to a CSV file, and a command-line client for easy data entry.

## 🚀 Features

*   **gRPC Communication:** Fast and efficient client-server communication using Protocol Buffers.
*   **Thread-Safe Storage:** The server uses mutexes to ensure CSV writes don't collide if multiple clients send data simultaneously.
*   **CLI Client:** Easy-to-use command-line interface with flags for quick data entry.
*   **Automatic Formatting:** Automatically creates the CSV file and headers if they don't exist, and defaults to the current date if no date is provided.

## 📂 Project Structure

```text
bp_project/
├── go.mod                      # Go module dependencies
├── proto/
│   ├── bp.proto                # gRPC service and message definitions
│   ├── bp.pb.go                # Generated protocol buffer code
│   └── bp_grpc.pb.go           # Generated gRPC client/server code
├── server/
│   └── main.go                 # gRPC server implementation
└── client/
    └── main.go                 # CLI client implementation

Intialize the Go Module
Open your terminal in the root bloodpressure/ folder and run:
go mod init bloodpressure
go get google.golang.org/grpc google.golang.org/protobuf


Start the server:
go run server/main.go

Send data using the client (in a new terminal window):
go run client/main.go -top=120 -bottom=80 -heart=72