package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ReniPY/wether-service/Internal/client/http/geocoding"
	"github.com/ReniPY/wether-service/Internal/client/http/open_meteo"
	"github.com/ReniPY/wether-service/Internal/repository"
	"github.com/go-chi/chi/v5"
)

type Handlers struct {
	repo *repository.Repository
}

func NewHandlers(repo *repository.Repository) *Handlers {
	return &Handlers{repo: repo}
}

func (h *Handlers) CityHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	httpClient := &http.Client{
		Timeout: time.Second * 10,
	}
	geocodingClient := geocoding.NewClient(httpClient)
	openMeteoClient := open_meteo.NewClient(httpClient)

	city := chi.URLParam(r, "city")
	fmt.Printf("Requested city: %s\n", city)

	geoRes, err := geocodingClient.GetCoords(city)
	if err != nil {
		log.Println(err)
		http.Error(w, "Failed to get city coordinates", http.StatusInternalServerError)
		return
	}

	openMetRes, err := openMeteoClient.GetTemperature(geoRes.Latitude, geoRes.Longitude)
	if err != nil {
		log.Println(err)
		http.Error(w, "Failed to get temperature", http.StatusInternalServerError)
		return
	}

	exists, err := h.repo.CityExists(ctx, city)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if !exists {
		raw, err := json.Marshal(openMetRes)
		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		_, err = w.Write(raw)
		if err != nil {
			log.Println(err)
			return
		}

		_, err = h.repo.AddCity(ctx, city, openMetRes.Current.Temperature2m, time.Now())
		if err != nil {
			log.Println(err)
		}
	} else {
		// Город есть - получаем данные из БД
		weather, err := h.repo.GetCity(ctx, city)
		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		
		raw, err := json.Marshal(weather)
		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		_, err = w.Write(raw)
		if err != nil {
			log.Println(err)
		}
	}

}

func (h *Handlers) DbHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	data, err := h.repo.GetTable(ctx)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	raw, err := json.Marshal(data)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	_, err = w.Write(raw)
	if err != nil {
		log.Println(err)
	}
}
