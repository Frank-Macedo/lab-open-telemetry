package interfaces

import (
	"context"

	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/domain/entities"
	valueobject "github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/domain/valueObject"
)

type CepInterface interface {
	GetAddress(cep valueobject.Cep, ctx context.Context) (*entities.Address, error)
}
