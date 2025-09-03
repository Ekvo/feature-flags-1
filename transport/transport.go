package transport

import (
	"feature-flags-1/service"
	"github.com/gofiber/fiber/v2"
)

// обертка для *fiber.App

type Transport struct {
	app *fiber.App
}

func NewTransport(app *fiber.App) *Transport {
	return &Transport{app: app}
}

func (t *Transport) Routes(flagService *service.FlagService) {
	app := t.app

	/*
		   :data_type

			model/flags.go
			определяем с каким типом флага работаем
				const (
					StandartFlagData = iota + 1 // работаем с форматом FlagData
					DefaultFlagData             // FlagDefaultData
					FullFlagData                // Flag
				)
	*/

	app.Get("/flags/:data_type", RetrieveListOfFlags(flagService))
	app.Post("/flags/:data_type", RetrieveListOfFlagsByNames(flagService))
	app.Get("/flags/:name/:data_type", RetrieveTypeOfFlagByNameAndType(flagService))
	app.Post("/flags", NewFlag(flagService))
	app.Put("/flags/:name/:data_type", UpdateFlagByNameAndType(flagService))
	app.Delete("/flags/:name", DeleteFlagByName(flagService))
}
