package open_meteo

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Responce struct {
	Current struct {
		Time          string  `json:"time"`
		Temperature2m float64 `json:"temperature_2m"`
	}
}

type Client struct {
	httpClient *http.Client
}

func NewClient(httpClient *http.Client) *Client {
	return &Client{
		httpClient: httpClient,
	}
}

func (c *Client) GetTemperature(lat, long float64) (Responce, error) {
	res, err := c.httpClient.Get(
		fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current=temperature_2m",
			lat,
			long,
		),
	)
	if err != nil {
		return Responce{}, err
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return Responce{}, fmt.Errorf("status code %d", res.StatusCode)
	}

	var responce Responce

	err = json.NewDecoder(res.Body).Decode(&responce)
	if err != nil {
		return Responce{}, err
	}
	return responce, nil
}
