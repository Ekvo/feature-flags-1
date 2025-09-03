package main

import (
	"context"
	"database/sql"
	"feature-flags-1/config"
	"feature-flags-1/lib/validate"
	migration "feature-flags-1/migrations"
	"feature-flags-1/models"
	"feature-flags-1/transport"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "github.com/jackc/pgx/stdlib"
	"gopkg.in/reform.v1"
	"gopkg.in/reform.v1/dialects/postgresql"

	"feature-flags-1/service"
	"github.com/hashicorp/golang-lru/v2/expirable"
)

func main() {
	ctx := context.Background()

	if err := validate.NewValidate(); err != nil {
		log.Fatalf("main: validate error - {%v}", err)
	}

	cfg, err := config.NewConfig(".env")
	if err != nil {
		log.Fatalf("main: config.NewConfig error - {%v}", err)
	}

	mig := migration.NewMigration(&cfg.Migrations)
	if err := mig.Up(ctx); err != nil {
		log.Fatalf("main: mig.Up error - {%v}", err)
	}

	dsn := cfg.DB.URL //"postgres://ekvo:qwert12345@localhost/ekvodb?sslmode=disable"
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		log.Printf("main: db.Ping error - {%v}", err)
		return
	}

	reformDB := reform.NewDB(db, postgresql.Dialect, reform.NewPrintfLogger(log.Printf))
	cache := expirable.NewLRU[string, models.Flag](cfg.Cache.Size, nil, cfg.Cache.TTL)
	flagService := service.NewFlagService(reformDB, cache)

	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  cfg.Server.ShutDown,
	})
	routes := transport.NewTransport(app)
	routes.Routes(flagService)

	go func() {
		addr := net.JoinHostPort(cfg.Server.HOST, cfg.Server.Port)
		if err := app.Listen(addr); err != nil && err != http.ErrServerClosed {
			log.Printf("go main:app.Listen error - {%v}", err)
			return
		}
	}()

	c := make(chan os.Signal, 3)
	signal.Notify(c,
		os.Interrupt,
		syscall.SIGTERM,
		syscall.SIGINT,
	)
	<-c
	log.Println("Получен сигнал завершения, останавливаем сервер...")

	ctx, cancel := context.WithTimeout(ctx, cfg.Server.ShutDown)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Printf("main: app.Shutdown error - {%v}", err)
		return
	}

	log.Println("Сервер остановлен корректно.")
}
