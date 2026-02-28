package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"net/http"
	"time"

	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/api/handlers"
	common "github.com/Frank-Macedo/lab-forecast-otel/common/observability"
	"github.com/gorilla/mux"
	"go.opentelemetry.io/otel"
)

func main() {

	signCh := make(chan os.Signal, 1)
	signal.Notify(signCh, os.Interrupt)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	shutdown, err := common.InitProvider("AppForecast", os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))

	tracer := otel.Tracer("AppForecast")
	ctx, span := tracer.Start(ctx, "main")
	defer span.End()

	if err != nil {
		panic(err)
	}

	defer func() {
		if err := shutdown(ctx); err != nil {
			panic(err)
		}
	}()

	router := mux.NewRouter()
	router.HandleFunc("/temperature/{cep}", handlers.GetTemperature).Methods("GET")
	router.HandleFunc("/", handlers.Welcome).Methods("GET")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Handler:      router,
		Addr:         "0.0.0.0:" + port,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())

}
