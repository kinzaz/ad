package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("failed to connect to click-processor: %v", err)
	}
	defer conn.Close()

	client := pb.NewClickServiceClient(conn)

	http.HandleFunc("/click", func(w http.ResponseWriter, r *http.Request) {
		adID := r.URL.Query().Get("adId")
		userID := r.URL.Query().Get("userId")

		if adID == "" || userID == "" {
			http.Error(w, "missing adId or userId", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		resp, err := client.ProcessClick(ctx, &pb.ClickRequest{
			AdId:   adID,
			UserId: userID,
		})
		if err != nil {
			http.Error(w, fmt.Sprintf("gRPC error: %v", err), http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "Click processed: %s", resp.Status)
	})

	fmt.Println("API Gateway started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
