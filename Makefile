# Define the module name and binary output directories
MODULE = github.com/penguinpoweredapps/bloodpressure
BIN_DIR = bin
SERVER_BIN = $(BIN_DIR)/server
CLIENT_BIN = $(BIN_DIR)/client
PROTO_FILE = proto/bp.proto

# --- OS Detection & Path Handling ---
# Windows uses different commands for cleaning and requires .exe extensions
ifeq ($(OS),Windows_NT)
	SERVER_OUT = $(SERVER_BIN).exe
	CLIENT_OUT = $(CLIENT_BIN).exe
	CLEAN_CMD = if exist $(BIN_DIR) rmdir /S /Q $(BIN_DIR)
else
	SERVER_OUT = $(SERVER_BIN)
	CLIENT_OUT = $(CLIENT_BIN)
	CLEAN_CMD = rm -rf $(BIN_DIR)
endif

# --- Default Target ---
.PHONY: all
all: proto build

# --- Core Commands ---
.PHONY: build
build: ## Build both the server and the client for your current OS
	go build -o $(SERVER_OUT) ./server/main.go
	go build -o $(CLIENT_OUT) ./client/main.go

.PHONY: proto
proto: ## Compile the protocol buffers
	protoc --go_out=. --go_opt=module=$(MODULE) --go-grpc_out=. --go-grpc_opt=module=$(MODULE) $(PROTO_FILE)

.PHONY: clean
clean: ## Remove the compiled binaries
	$(CLEAN_CMD)

.PHONY: tidy
tidy: ## Clean up and download Go module dependencies
	go mod tidy

# --- Run Commands (for development) ---
.PHONY: run-server
run-server: ## Run the gRPC server
	go run ./server/main.go

.PHONY: run-client
run-client: ## Run the gRPC client with default test data
	go run ./client/main.go -top=120 -bottom=80 -heart=72

# --- Cross-Compilation Targets ---
.PHONY: build-all
build-all: build-linux build-windows build-mac build-mac-m1 ## Build for all major platforms

.PHONY: build-linux
build-linux:
	GOOS=linux GOARCH=amd64 go build -o $(BIN_DIR)/linux_amd64/server ./server/main.go
	GOOS=linux GOARCH=amd64 go build -o $(BIN_DIR)/linux_amd64/client ./client/main.go

.PHONY: build-windows
build-windows:
	GOOS=windows GOARCH=amd64 go build -o $(BIN_DIR)/windows_amd64/server.exe ./server/main.go
	GOOS=windows GOARCH=amd64 go build -o $(BIN_DIR)/windows_amd64/client.exe ./client/main.go

.PHONY: build-mac
build-mac:
	GOOS=darwin GOARCH=amd64 go build -o $(BIN_DIR)/darwin_amd64/server ./server/main.go
	GOOS=darwin GOARCH=amd64 go build -o $(BIN_DIR)/darwin_amd64/client ./client/main.go

.PHONY: build-mac-m1
build-mac-m1:
	GOOS=darwin GOARCH=arm64 go build -o $(BIN_DIR)/darwin_arm64/server ./server/main.go
	GOOS=darwin GOARCH=arm64 go build -o $(BIN_DIR)/darwin_arm64/client ./client/main.go