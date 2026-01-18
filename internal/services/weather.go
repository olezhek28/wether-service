package services

import (
	"context"
	"time"

	"github.com/olezhek28/wether-service/internal/domain/models"
)

// WeatherSaver определяет контракт для сохранения погодных данных
// Это интерфейс, который абстрагирует конкретную реализацию хранилища
type WeatherSaver interface {
	CreateWeatherCity(ctx context.Context, name string, temperature float64, timestamp time.Time) error
}

// WeatherProvider определяет контракт для получения погодных данных
// Интерфейс позволяет работать с разными источниками данных (БД, API, кэш и т.д.)
type WeatherProvider interface {
	ReadWeatherByCity(ctx context.Context, city string) (models.WeatherDTO, error)
}

// WeatherCache определяет контракт для работы с кэшем погодных данных
// Абстрагирует механизм временного хранения данных (in-memory, Redis и т.д.)
// Используется для ускорения доступа и снижения нагрузки на основные источники данных
type WeatherCache interface {
	Get(ctx context.Context) (models.WeatherDTO, error)
	Set(ctx context.Context, weather models.WeatherDTO) error
}

// WeatherService представляет сервисный слой для работы с погодными данными
// Реализует бизнес-логику приложения, используя внедренные зависимости
type WeatherService struct {
	weatherSaver    WeatherSaver    // зависимость для сохранения данных
	weatherProvider WeatherProvider // зависимость для получения данных
	weatherCache    WeatherCache
}

// New создает новый экземпляр WeatherService с внедренными зависимостями
// Принимает реализации интерфейсов WeatherSaver и WeatherProvider
// Это пример Dependency Injection (DI) - принцип инверсии зависимостей
func New(weatherSaver WeatherSaver, weatherProvider WeatherProvider, weatherCache WeatherCache) *WeatherService {
	return &WeatherService{
		weatherSaver:    weatherSaver,
		weatherProvider: weatherProvider,
		weatherCache:    weatherCache,
	}
}

// AddWeather добавляет новые погодные данные для города
// Делегирует операцию сохранения реализации WeatherSaver
// Является фасадом над методом хранилища, может содержать дополнительную бизнес-логику
func (w *WeatherService) AddWeather(ctx context.Context, name string, temperature float64, timestamp time.Time) error {
	err := w.weatherSaver.CreateWeatherCity(ctx, name, temperature, timestamp)
	if err != nil {
		return err
	}

	weather := models.WeatherDTO{
		Name:        name,
		Temperature: temperature,
		Timestamp:   timestamp,
	}

	err = w.weatherCache.Set(ctx, weather)
	if err != nil {
		return err
	}

	return nil
}

// GetWeather получает погодные данные для указанного города
// Возвращает данные в формате доменной модели Weather
// Преобразует DTO (Data Transfer Object) в доменную модель
func (w *WeatherService) GetWeather(ctx context.Context, city string) (models.Weather, error) {
	var weather models.Weather // Доменная модель для возврата

	cache, err := w.weatherCache.Get(ctx)
	if err == nil {
		cache.ToWeather(&weather)
		return weather, nil // Возвращаем доменную модель
	}

	// Получаем данные через провайдер в формате DTO
	dto, err := w.weatherProvider.ReadWeatherByCity(ctx, city)
	if err != nil {
		return models.Weather{}, err // Возвращаем ошибку если данные не получены
	}

	// Преобразуем DTO в доменную модель
	// Метод ToWeather вероятно заполняет поля структуры Weather
	dto.ToWeather(&weather)
	return weather, nil // Возвращаем доменную модель
}
