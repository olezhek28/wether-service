package storage

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/olezhek28/wether-service/internal/domain/models"
	"github.com/redis/go-redis/v9"
)

const key = "weather"

// WeatherRedis представляет реализацию WeatherCache на основе Redis
// Инкапсулирует логику сериализации и взаимодействия с Redis-хранилищем
// Используется как кэш для погодных данных
type WeatherRedis struct {
	r *redis.Client // клиент Redis
}

// NewWeatherRedis создает новый экземпляр WeatherRedis
// Принимает инициализированный Redis-клиент
func NewWeatherRedis(r *redis.Client) *WeatherRedis {
	return &WeatherRedis{r}
}

// Get возвращает погодные данные из Redis-кэша
// Выполняет десериализацию данных в WeatherDTO
// Если ключ отсутствует, возвращает доменную ошибку "not found"
func (w *WeatherRedis) Get(ctx context.Context) (models.WeatherDTO, error) {
	var weather models.WeatherDTO

	bytes, err := w.r.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return models.WeatherDTO{}, errors.New("not found")
		}

		return models.WeatherDTO{}, err
	}

	if err := json.Unmarshal(bytes, &weather); err != nil {
		return weather, err
	}

	return weather, nil
}

// Set сохраняет погодные данные в Redis-кэше
// Сериализует WeatherDTO в JSON
// Устанавливает TTL для автоматической инвалидации кэша
func (w *WeatherRedis) Set(ctx context.Context, weather models.WeatherDTO) error {
	bytes, err := json.Marshal(weather)
	if err != nil {
		return err
	}

	if err := w.r.Set(ctx, key, bytes, 1*time.Minute).Err(); err != nil {
		return err
	}

	return nil
}
