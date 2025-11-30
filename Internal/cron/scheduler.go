package cron

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/ReniPY/wether-service/Internal/client/http/geocoding"
	"github.com/ReniPY/wether-service/Internal/client/http/open_meteo"
	"github.com/ReniPY/wether-service/Internal/repository"
)

type Job func()

type Scheduler struct {
	interval time.Duration
	job      Job
	stopChan chan struct{}
}

// Создаём новый планировщик
func NewScheduler(interval time.Duration, job Job) *Scheduler {
	return &Scheduler{
		interval: interval,
		job:      job,
		stopChan: make(chan struct{}),
	}
}

// Запуск планировщика
func (s *Scheduler) Start() {
	go func() {
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.job()
			case <-s.stopChan:
				return
			}
		}
	}()
}

// Остановка планировщика
func (s *Scheduler) Stop() {
	close(s.stopChan)
}

type WeatherUpdateJob struct {
	repo            *repository.Repository
	geocodingClient interface {
		GetCoords(city string) (geocoding.Responce, error)
	}
	openMeteoClient *open_meteo.Client
}

func NewWeatherUpdateJob(repo *repository.Repository) *WeatherUpdateJob {
	httpClient := &http.Client{
		Timeout: time.Second * 10,
	}

	return &WeatherUpdateJob{
		repo:            repo,
		geocodingClient: geocoding.NewClient(httpClient),
		openMeteoClient: open_meteo.NewClient(httpClient),
	}
}

func (j *WeatherUpdateJob) UpdateAllCities() {
	ctx := context.Background()

	// Получаем все города из БД
	cities, err := j.repo.GetAllCities(ctx)
	if err != nil {
		log.Printf("Failed to get cities from database: %v", err)
		return
	}

	if len(cities) == 0 {
		log.Println("No cities found in database")
		return
	}

	log.Printf("Starting update for %d cities", len(cities))

	// Обновляем каждый город
	for _, cityWeather := range cities {
		city := cityWeather.City

		// Получаем координаты города
		geoRes, err := j.geocodingClient.GetCoords(city)
		if err != nil {
			log.Printf("Failed to get coordinates for city %s: %v", city, err)
			continue
		}

		// Получаем температуру
		openMetRes, err := j.openMeteoClient.GetTemperature(geoRes.Latitude, geoRes.Longitude)
		if err != nil {
			log.Printf("Failed to get temperature for city %s: %v", city, err)
			continue
		}

		// Обновляем в БД
		err = j.repo.UpdateCity(ctx, city, openMetRes.Current.Temperature2m, time.Now())
		if err != nil {
			log.Printf("Failed to update city %s in database: %v", city, err)
			continue
		}

		log.Printf("Successfully updated city %s: temperature %.1f°C", city, openMetRes.Current.Temperature2m)
	}

	log.Println("Weather update completed")
}
