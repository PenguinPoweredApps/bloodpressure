package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/penguinpoweredapps/bloodpressure/proto"
)

func main() {
	dayFlag := flag.String("day", time.Now().Format("2006-01-02"), "Date of the record in YYYY-MM-DD format (defaults to today)")
	topFlag := flag.Int("top", 0, "Top level (Systolic) blood pressure")
	bottomFlag := flag.Int("bottom", 0, "Bottom level (Diastolic) blood pressure")
	heartFlag := flag.Int("heart", 0, "Heart beat (bpm)")

	flag.Parse()

	if *topFlag == 0 || *bottomFlag == 0 || *heartFlag == 0 {
		fmt.Println("Error: Missing required blood pressure readings.")
		fmt.Println("Usage example: go run client/main.go -top=120 -bottom=80 -heart=72")
		flag.PrintDefaults()
		os.Exit(1)
	}

	serverAddr := "localhost:50051"

	conn, err := grpc.NewClient(serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewBloodPressureServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	req := &pb.RecordRequest{
		Day:         *dayFlag,
		TopLevel:    int32(*topFlag),
		BottomLevel: int32(*bottomFlag),
		HeartBeat:   int32(*heartFlag),
	}

	log.Printf("Sending record: Day=%s, Top=%d, Bottom=%d, HeartBeat=%d",
		req.GetDay(), req.GetTopLevel(), req.GetBottomLevel(), req.GetHeartBeat())

	res, err := client.RecordBloodPressure(ctx, req)
	if err != nil {
		log.Fatalf("could not record blood pressure: %v", err)
	}

	log.Printf("Server Response: Success=%t, Message=%s", res.GetSuccess(), res.GetMessage())
}
