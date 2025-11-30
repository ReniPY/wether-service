package repository

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

type Weather struct {
	ID          int
	City        string
	LastTime    time.Time
	Temperature float64
}

type Repository struct {
	db *pgx.Conn
}

func NewRepository(db *pgx.Conn) *Repository {
	return &Repository{db: db}
}

const (
	queryAlldb      = `SELECT * FROM weather;`
	queryCityExists = `SELECT EXISTS(SELECT 1 FROM weather WHERE city = $1);`
	queryInsertCity = `INSERT INTO weather (city, lasttime, temperature) VALUES ($1, $2, $3) RETURNING id;`
	queryGetCity    = `SELECT city, lasttime, temperature FROM weather WHERE city = $1`
	queryUpdateCity = `UPDATE weather SET lasttime = $1, temperature = $2 WHERE city = $3;`
)

func (r *Repository) GetTable(ctx context.Context) ([]Weather, error) {
	rows, err := r.db.Query(ctx, queryAlldb)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	defer rows.Close()

	var res []Weather
	for rows.Next() {
		var w Weather
		if err := rows.Scan(&w.ID, &w.City, &w.LastTime, &w.Temperature); err != nil {
			return nil, err
		}
		res = append(res, w)
	}

	return res, nil
}

// CityExists проверяет, существует ли город в базе данных
func (r *Repository) CityExists(ctx context.Context, city string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, queryCityExists, city).Scan(&exists)
	if err != nil {
		log.Println(err)
		return false, err
	}
	return exists, nil
}

// AddCity добавляет новый город в базу данных с указанной температурой и временем
func (r *Repository) AddCity(ctx context.Context, city string, temperature float64, lastTime time.Time) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, queryInsertCity, city, lastTime, temperature).Scan(&id)
	if err != nil {
		log.Println(err)
		return 0, err
	}
	return id, nil
}

func (r *Repository) GetCity(ctx context.Context, city string) (*Weather, error) {
	var w Weather

	err := r.db.QueryRow(ctx, queryGetCity, city).Scan(&w.City, &w.LastTime, &w.Temperature)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	return &w, nil
}

// UpdateCity обновляет время и температуру для существующего города
func (r *Repository) UpdateCity(ctx context.Context, city string, temperature float64, lastTime time.Time) error {
	_, err := r.db.Exec(ctx, queryUpdateCity, lastTime, temperature, city)
	if err != nil {
		log.Println(err)
		return err
	}
	return nil
}

// GetAllCities возвращает список всех городов из базы данных
func (r *Repository) GetAllCities(ctx context.Context) ([]Weather, error) {
	return r.GetTable(ctx)
}
