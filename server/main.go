package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"sync"

	"google.golang.org/grpc"

	pb "github.com/penguinpoweredapps/bloodpressure/proto"
)

const csvFile = "blood_pressure_records.csv"

type server struct {
	pb.UnimplementedBloodPressureServiceServer
	mu sync.Mutex
}

func (s *server) RecordBloodPressure(ctx context.Context, req *pb.RecordRequest) (*pb.RecordResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.OpenFile(csvFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	stat, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to read file stats: %w", err)
	}

	if stat.Size() == 0 {
		if err := writer.Write([]string{"Day", "Top Level", "Bottom Level", "Heart Beat"}); err != nil {
			return nil, fmt.Errorf("failed to write headers: %w", err)
		}
	}

	record := []string{
		req.GetDay(),
		strconv.Itoa(int(req.GetTopLevel())),
		strconv.Itoa(int(req.GetBottomLevel())),
		strconv.Itoa(int(req.GetHeartBeat())),
	}

	if err := writer.Write(record); err != nil {
		return nil, fmt.Errorf("failed to write record: %w", err)
	}

	return &pb.RecordResponse{
		Success: true,
		Message: "Record saved successfully to " + csvFile,
	}, nil
}

func main() {
	port := ":50051"
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("failed to listen on port %s: %v", port, err)
	}

	s := grpc.NewServer()
	pb.RegisterBloodPressureServiceServer(s, &server{})

	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
