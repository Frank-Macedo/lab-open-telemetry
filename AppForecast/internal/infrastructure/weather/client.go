package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/internal/domain/entities"
	"go.opentelemetry.io/otel"
)

const WeatherURL = "http://api.weatherapi.com/v1/current.json?key=%s&q=%s&aqi=no"

type WeatherClient struct {
}

func NewWeatherClient() *WeatherClient {
	return &WeatherClient{}
}

func (wc *WeatherClient) GetTemperature(address entities.Address, ctx context.Context) (*entities.Weather, error) {

	ctx, spanGetTemperature := otel.Tracer("WeatherClient").Start(ctx, "WeatherClient.GetTemperature")
	defer spanGetTemperature.End()

	key := os.Getenv("API_KEY")

	url := fmt.Sprintf(WeatherURL, key, url.QueryEscape(address.Localidade+","+address.Uf))

	spanGetTemperature.AddEvent("calling Weather API")
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	spanGetTemperature.AddEvent("response received from Weather API")

	if resp.StatusCode != http.StatusOK {
		spanGetTemperature.RecordError(fmt.Errorf("failed to get weather data: status code %d", resp.StatusCode))
		return nil, fmt.Errorf("failed to get weather data: status code %d", resp.StatusCode)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	spanGetTemperature.AddEvent("weather data read from response body")

	var weather entities.Weather
	err = json.Unmarshal(body, &weather)
	if err != nil {
		spanGetTemperature.RecordError(err)
		return nil, err
	}

	spanGetTemperature.AddEvent("weather data unmarshalled")
	return &weather, nil
}
