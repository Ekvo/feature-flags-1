package main

import (
	"context"
	"database/sql"
	"errors"
	"feature-flags-1/config"
	"feature-flags-1/deserializer"
	"feature-flags-1/lib/validate"
	migration "feature-flags-1/migrations"
	"feature-flags-1/models"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "github.com/jackc/pgx/stdlib"
	"gopkg.in/reform.v1"
	"gopkg.in/reform.v1/dialects/postgresql"

	"feature-flags-1/service"
	"github.com/hashicorp/golang-lru/v2/expirable"
)

var (
	ErrParamName     = errors.New("'name' parameter is required")
	ErrParamFlagType = errors.New("'flag_type' parameter is invalid")
)

func main() {
	if err := validate.NewValidate(); err != nil {
		log.Fatalf("main: validate error - {%v}", err)
	}

	cfg, err := config.NewConfig(".env")
	if err != nil {
		log.Fatalf("main: config.NewConfig error - {%v}", err)
	}

	mig := migration.NewMigration(&cfg.Migrations)
	if err := mig.Up(context.Background()); err != nil {
		log.Fatalf("main: mig.Up error - {%v}", err)
	}

	// Подключение к БД
	dsn := cfg.DB.URL //"postgres://ekvo:qwert12345@localhost/ekvodb?sslmode=disable"
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	defer db.Close()
	// Проверка подключения
	if err = db.Ping(); err != nil {
		log.Fatal("Failed to ping database: ", err)
	}

	// Настройка reform.DB
	reformDB := reform.NewDB(db, postgresql.Dialect, reform.NewPrintfLogger(log.Printf))
	// Создание потокобезопасного LRU-кэша на
	cache := expirable.NewLRU[string, *models.Flag](128, nil, 5*time.Minute)
	// Создание сервиса
	flagService := service.NewFlagService(reformDB, cache)
	// Настройка Fiber
	app := fiber.New(fiber.Config{
		// Таймауты для graceful shutdown
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  10 * time.Second,
	})

	// Маршруты

	// Получить все флаги
	app.Get("/flags/:data_type", func(c *fiber.Ctx) error {
		dataType := c.Params("data_type")
		flagType, err := strconv.Atoi(dataType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamFlagType.Error()})
		}

		flags, err := flagService.ListFlags(c.Context(), flagType)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(flags)
	})

	// Получить флаг по имени
	app.Get("/flags/:name/:data_type", func(c *fiber.Ctx) error {
		dataType := c.Params("data_type")
		flagType, err := strconv.Atoi(dataType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid data type"})
		}
		name := c.Params("name")
		flag, err := flagService.GetFlag(c.Context(), name, flagType)
		if err != nil {
			if errors.Is(err, reform.ErrNoRows) {
				return c.Status(404).JSON(fiber.Map{"error": "Flag not found"})
			}
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(flag)
	})

	//// Проверить, включен ли флаг
	//app.Get("/flags/:name/enabled", func(c *fiber.Ctx) error {
	//	name := c.Params("name")
	//	enabled, err := flagService.IsEnabled(name)
	//	if err != nil {
	//		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	//	}
	//	return c.JSON(fiber.Map{"name": name, "enabled": enabled})
	//})

	// Создать флаг
	app.Post("/flags", func(c *fiber.Ctx) error {
		deserialize, _ := deserializer.NewFlagDecode(models.FullFlagData)

		if err := deserialize.Decode(c); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		flag, ok := deserialize.FlagModel()
		if !ok {
			return c.Status(400).JSON(fiber.Map{"error": deserializer.ErrFlagDecodeModel.Error()})
		}

		//var flag models.Flag
		//if err := c.BodyParser(&flag); err != nil {
		//	return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		//}

		//if flag.FlagName == "" || len(flag.FlagName) > 255 {
		//	return c.Status(400).JSON(fiber.Map{"error": "invalid flag_name"})
		//}

		if err := flagService.CreateFlag(flag); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(201).JSON(flag)
	})

	// Обновить флаг
	app.Put("/flags/:name/:data_type", func(c *fiber.Ctx) error {
		dataType := c.Params("data_type")
		flagType, err := strconv.Atoi(dataType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamFlagType.Error()})
		}
		name := strings.TrimSpace(c.Params("name"))
		if name == "" {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamName.Error()})
		}
		deserialize, err := deserializer.NewFlagDecode(flagType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		if err := deserialize.Decode(c); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		newFlag, ok := deserialize.FlagModel()
		if !ok {
			return c.Status(400).JSON(fiber.Map{"error": deserializer.ErrFlagDecodeModel.Error()})
		}
		if newFlag.FlagName != name {
			return c.Status(400).JSON(fiber.Map{"error": "flag_name mismatch"})
		}

		//var newFlag models.Flag
		//if err := c.BodyParser(&newFlag); err != nil {
		//	return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		//}

		if err := flagService.UpdateFlag(c.Context(), newFlag, flagType); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(newFlag)
	})

	// Удалить флаг
	app.Delete("/flags/:name", func(c *fiber.Ctx) error {
		name := strings.TrimSpace(c.Params("name"))
		if name == "" {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamName.Error()})
		}
		if err := flagService.DeleteFlag(c.Context(), name); err != nil {
			if errors.Is(err, reform.ErrNoRows) {
				return c.Status(404).JSON(fiber.Map{"error": "Flag not found"})
			}
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.SendStatus(204)
	})

	// === Запуск сервера в горутине ===
	go func() {
		addr := net.JoinHostPort(cfg.Server.HOST, cfg.Server.Port)
		if err := app.Listen(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка при запуске сервера: %v", err)
		}
	}()

	// === Ожидание сигнала завершения ===
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// Блокируем выполнение, ожидая сигнал
	<-c
	log.Println("Получен сигнал завершения, останавливаем сервер...")

	// === Graceful shutdown ===
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutDown)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Fatalf("Ошибка при graceful shutdown: %v", err)
	}

	log.Println("Сервер остановлен корректно.")
}
