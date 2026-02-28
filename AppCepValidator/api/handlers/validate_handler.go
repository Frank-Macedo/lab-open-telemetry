package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	valueobject "github.com/Frank-Macedo/lab-forecast-otel/AppCepValidator/domain/valueObject"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

const urlOutroServico = "http://forecast:8080/temperature/%s"

type CepRequest struct {
	Cep string `json:"cep"`
}

func Welcome(w http.ResponseWriter, r *http.Request) {

	carrier := propagation.HeaderCarrier(r.Header)

	ctx := r.Context()
	ctx = propagation.TraceContext{}.Extract(ctx, carrier)

	ctx, spanWelcome := otel.Tracer("Welcome").Start(ctx, "WelcomeHandler")
	defer spanWelcome.End()

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Welcome to Validate Cep API!"))
}

func ValidateCep(w http.ResponseWriter, r *http.Request) {

	carrier := propagation.HeaderCarrier(r.Header)

	ctx := r.Context()
	ctx = propagation.TraceContext{}.Extract(ctx, carrier)

	ctx, spanValidadeCep := otel.Tracer("ValidateCep").Start(ctx, "ValidateCepHandler")
	defer spanValidadeCep.End()

	ctx, spanCallOtherService := otel.Tracer("AppForecast").Start(ctx, "AppCepValidator-Call-AppForecast")
	defer spanCallOtherService.End()

	var param CepRequest

	err := json.NewDecoder(r.Body).Decode(&param)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	cep, err := valueobject.NewCep(param.Cep)
	if err != nil {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	req := http.Request{
		Method: http.MethodGet,
		URL:    nil,
		Header: make(http.Header),
	}

	req.URL, err = url.Parse(fmt.Sprintf(urlOutroServico, cep))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))
	resp, err := http.DefaultClient.Do(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	w.WriteHeader(resp.StatusCode)
	_, err = io.Copy(w, resp.Body)

}
