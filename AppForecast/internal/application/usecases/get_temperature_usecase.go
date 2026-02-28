package usecases

import (
	"context"
	"errors"

	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/domain/entities"
	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/domain/interfaces"
	valueobject "github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/domain/valueObject"
	"go.opentelemetry.io/otel"
)

type GetTemperatureUseCase struct {
	temperatureInterface interfaces.WeatherInterface
	cepInterface         interfaces.CepInterface
}

func NewGetTemperatureUseCase(temperatureInterface interfaces.WeatherInterface, cepInterface interfaces.CepInterface) *GetTemperatureUseCase {
	return &GetTemperatureUseCase{
		temperatureInterface: temperatureInterface,
		cepInterface:         cepInterface,
	}
}

func (uc *GetTemperatureUseCase) Execute(cep valueobject.Cep, ctx context.Context) (*entities.Weather, error) {

	ctx, spanGetTemperature := otel.Tracer("GetTemperatureUseCase").Start(ctx, "GetTemperatureUseCase")
	defer spanGetTemperature.End()

	address, err := uc.cepInterface.GetAddress(cep, ctx)
	if err != nil {
		return nil, errors.New("Invalid zipcode")
	}
	if address.Erro != "" {
		return nil, errors.New("can not find zipcode")
	}

	weather, err := uc.temperatureInterface.GetTemperature(*address, ctx)
	if err != nil {
		return nil, err
	}
	return weather, nil
}
