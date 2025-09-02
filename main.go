package main

import (
	"database/sql"
	"errors"
	"feature-flags-1/models"
	lru "github.com/hashicorp/golang-lru/v2"
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "github.com/jackc/pgx/stdlib"
	"gopkg.in/reform.v1"
	"gopkg.in/reform.v1/dialects/postgresql"

	"feature-flags-1/service"
	"github.com/hashicorp/golang-lru/v2/expirable"
)

func main() {
	// Подключение к БД
	dsn := "postgres://ekvo:qwert12345@localhost/ekvodb?sslmode=disable"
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

	// Создание потокобезопасного LRU-кэша на 128 элементов
	cache := expirable.NewLRU[string, *models.Flag](128, nil, 5*time.Minute)

	// Создание сервиса
	flagService := service.NewFlagService(reformDB, cache)
	// Настройка Fiber
	app := fiber.New()

	// Маршруты

	// Получить все флаги
	app.Get("/flags/:data_type", func(c *fiber.Ctx) error {
		dataType := c.Params("data_type")

		flagID, err := strconv.Atoi(dataType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid data type"})
		}

		flags, err := flagService.ListFlags(flagID)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(flags)
	})

	// Получить флаг по имени
	app.Get("/flags/:name/:data_type", func(c *fiber.Ctx) error {
		dataType := c.Params("data_type")
		flagID, err := strconv.Atoi(dataType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid data type"})
		}
		name := c.Params("name")
		flag, err := flagService.GetFlag(name, flagID)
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
		var flag models.Flag
		if err := c.BodyParser(&flag); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		if flag.FlagName == "" || len(flag.FlagName) > 255 {
			return c.Status(400).JSON(fiber.Map{"error": "invalid flag_name"})
		}

		if err := flagService.CreateFlag(&flag); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(201).JSON(flag)
	})

	// Обновить флаг
	app.Put("/flags/:name/:data_type", func(c *fiber.Ctx) error {
		dataType := c.Params("data_type")
		flagID, err := strconv.Atoi(dataType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid data type"})
		}
		name := c.Params("name")
		var flag models.Flag
		if err := c.BodyParser(&flag); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		if flag.FlagName != name {
			return c.Status(400).JSON(fiber.Map{"error": "flag_name mismatch"})
		}

		existing, err := flagService.GetFlag(name, service.FullFlagData)
		if err != nil {
			if errors.Is(err, reform.ErrNoRows) {
				return c.Status(404).JSON(fiber.Map{"error": "Flag not found"})
			}
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		if err := setUpdateFields(existing.(*models.Flag), &flag, flagID); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		if err := flagService.UpdateFlag(existing.(*models.Flag)); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(existing)
	})

	// Удалить флаг
	app.Delete("/flags/:name", func(c *fiber.Ctx) error {
		name := c.Params("name")
		if err := flagService.DeleteFlag(name); err != nil {
			if errors.Is(err, reform.ErrNoRows) {
				return c.Status(404).JSON(fiber.Map{"error": "Flag not found"})
			}
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.SendStatus(204)
	})

	// Запуск сервера
	log.Println("Server starting on :3000")
	log.Fatal(app.Listen(":8000"))
}

func setUpdateFields(toBase, fromReq *models.Flag, flag int) error {
	switch flag {
	case service.StandartFlagData:
		toBase.Data = fromReq.Data // JSONB как байты
	case service.DefaultFlagData:
		toBase.DefaultData = fromReq.DefaultData
	default:
		return errors.New("invalid flag")
	}
	toBase.Enable = fromReq.Enable
	toBase.ActiveFrom = fromReq.ActiveFrom
	toBase.UpdatedAt = fromReq.UpdatedAt
	return nil
}
