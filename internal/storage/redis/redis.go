package redis

import (
	"context"
	"fmt"

	"github.com/olezhek28/wether-service/internal/config"
	"github.com/redis/go-redis/v9"
)

// NewRedis создает и инициализирует Redis-клиент
// Выполняет конфигурацию подключения на основе параметров приложения
// Проверяет доступность Redis с помощью Ping при старте
// В случае недоступности Redis аварийно завершает приложение
func NewRedis(ctx context.Context, config *config.Config) *redis.Client {
	// Формируем параметры подключения к Redis
	opt := &redis.Options{
		Addr:       fmt.Sprintf("%s:%s", config.Redis.RedisHost, config.Redis.RedisPort), // адрес Redis-сервера
		Password:   config.Redis.RedisUserPassword,                                       // пароль пользователя
		ClientName: config.Redis.RedisUser,                                               // имя клиента
		DB:         0,                                                                    // номер базы данных
		MaxRetries: 5,                                                                    // количество повторных попыток при ошибках
	}

	// Создаем новый Redis-клиент
	client := redis.NewClient(opt)

	// Проверяем соединение с Redis
	// Ping используется как health-check при инициализации
	if err := client.Ping(ctx).Err(); err != nil {
		panic(err) // приложение не может работать без Redis
	}

	return client
}
