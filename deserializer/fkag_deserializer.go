package deserializer

import (
	"errors"
	"feature-flags-1/models"
	"github.com/gofiber/fiber/v2"
)

var ErrFlagDecodeModel = errors.New("flag deserialize failed")

// правило получения флага из запроса и возврат *models.Flag для работы с базой
type FlagDecode interface {
	Decode(c *fiber.Ctx) error
	models.FlagConstructor
}

// фабрика для полчения типа лвага
func NewFlagDecode(flagType int) (FlagDecode, error) {
	switch flagType {
	case models.StandartFlagData:
		return &models.FlagData{}, nil
	case models.DefaultFlagData:
		return &models.FlagDefaultData{}, nil
	case models.FullFlagData:
		return &models.Flag{}, nil
	default:
		return nil, models.ErrInvalidTypeOfFlag
	}
}
