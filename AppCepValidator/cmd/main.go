package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/Frank-Macedo/lab-forecast-otel/AppCepValidator/internal/web"
	common "github.com/Frank-Macedo/lab-forecast-otel/common/observability"
	"go.opentelemetry.io/otel"
)

func main() {

	signCh := make(chan os.Signal, 1)
	signal.Notify(signCh, os.Interrupt)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	shutdown, err := common.InitProvider("AppCepValidator", os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))

	if err != nil {
		panic(err)
	}

	defer func() {
		if err := shutdown(ctx); err != nil {
			panic(err)
		}
	}()

	tracer := otel.Tracer("AppCepValidator")
	ctx, span := tracer.Start(ctx, "main")
	defer span.End()

	server := web.NewServer()
	router := server.CreateServer()
	go func() {
		log.Println("Starting server on port 8081...")
		if err := http.ListenAndServe(":8081", router); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	select {
	case <-signCh:
		log.Println("Shutting down server...")
		cancel()
	case <-ctx.Done():
		log.Println("Server stopped")
	}
	_, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
}
