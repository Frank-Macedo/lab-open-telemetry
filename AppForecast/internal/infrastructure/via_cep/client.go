package viacep

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/domain/entities"
	valueobject "github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/domain/valueObject"
	"go.opentelemetry.io/otel"
)

const ViaCepURL = "https://viacep.com.br/ws/%s/json/"

type ViaCepClient struct {
}

func NewViaCepClient() *ViaCepClient {
	return &ViaCepClient{}
}

func (c *ViaCepClient) GetAddress(cep valueobject.Cep, ctx context.Context) (*entities.Address, error) {

	ctx, spanGetAddress := otel.Tracer("ViaCepClient").Start(ctx, "ViaCepClient.GetAddress")
	defer spanGetAddress.End()

	url := fmt.Sprintf(ViaCepURL, cep)

	resp, err := http.Get(url)
	if err != nil {
		spanGetAddress.RecordError(err)
		return nil, err
	}
	defer resp.Body.Close()

	spanGetAddress.AddEvent("calling ViaCEP API")

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		spanGetAddress.RecordError(err)
		return nil, err
	}

	spanGetAddress.AddEvent("response received from ViaCEP")

	var address entities.Address
	err = json.Unmarshal(body, &address)
	if err != nil {
		spanGetAddress.RecordError(err)
		return nil, err
	}

	spanGetAddress.AddEvent("address data unmarshalled")
	return &address, nil
}
