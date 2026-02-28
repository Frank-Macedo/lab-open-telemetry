package handlers

import (
	"fmt"
	"net/http"

	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/api/dto"
	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/application/usecases"
	valueobject "github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/domain/valueObject"
	viacep "github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/infrastructure/via_cep"
	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/infrastructure/weather"
	"github.com/gorilla/mux"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

func GetTemperature(w http.ResponseWriter, r *http.Request) {

	carrier := propagation.HeaderCarrier(r.Header)

	ctx := r.Context()
	ctx = propagation.TraceContext{}.Extract(ctx, carrier)

	ctx, spanGetTemperature := otel.Tracer("GetTemperature").Start(ctx, "GetTemperatureHandler")
	defer spanGetTemperature.End()

	vars := mux.Vars(r)
	cep, err := valueobject.NewCep(vars["cep"])
	if err != nil {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	cepClient := viacep.NewViaCepClient()
	weatherClient := weather.NewWeatherClient()

	TempUseCase := usecases.NewGetTemperatureUseCase(weatherClient, cepClient)
	weather, err := TempUseCase.Execute(cep, ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	response := dto.TemperatureResponse{
		City:  weather.Location.Name,
		TempC: weather.Current.TempC,
		TempF: weather.Current.TempF,
		TempK: weather.Current.TempC + 273.15,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"city": "%s", "temp_C": %.2f, "temp_F": %.2f, "temp_K": %.2f}`, response.City, response.TempC, response.TempF, response.TempK)
}
