package main

import (
	"context"
	"time"

	"github.com/ReniPY/wether-service/Internal/cron"
	"github.com/ReniPY/wether-service/Internal/repository"
	"github.com/ReniPY/wether-service/config"
	"github.com/ReniPY/wether-service/pkg/server"
	"github.com/ReniPY/wether-service/pkg/storage"
)

func main() {
	// Загружаем конфиг (.env внутри)
	cfg := config.New()

	// Подключаем БД через DSN из конфига
	conn := storage.NewDB(cfg.DB)
	defer conn.Close(context.Background())

	// Репозиторий использует подключение
	repo := repository.NewRepository(conn)

	// Cron job
	weatherJob := cron.NewWeatherUpdateJob(repo)
	scheduler := cron.NewScheduler(5*time.Minute, weatherJob.UpdateAllCities)
	scheduler.Start()

	// Сервер
	srv := server.New(repo)
	srv.Run()
}
