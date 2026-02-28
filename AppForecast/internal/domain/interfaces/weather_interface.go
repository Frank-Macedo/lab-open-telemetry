package interfaces

import (
	"context"

	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/domain/entities"
)

type WeatherInterface interface {
	GetTemperature(address entities.Address, ctx context.Context) (*entities.Weather, error)
}
