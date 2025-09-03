package transport

import (
	"errors"
	"feature-flags-1/deserializer"
	"feature-flags-1/models"
	"feature-flags-1/service"
	"github.com/gofiber/fiber/v2"
	"strconv"
	"strings"
)

var (
	ErrParamName                      = errors.New("'name' parameter is required")
	ErrParamFlagType                  = errors.New("'flag_type' parameter is invalid")
	ErrFlagNameMismatch               = errors.New("flag name mismatch")
	ErrServiceSliceOfFlagsNamesIsemty = errors.New("no flag names")
)

// Получить флаг по имени и типу
func RetrieveTypeOfFlagByNameAndType(flagService *service.FlagService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		dataType := c.Params("data_type")
		flagType, err := strconv.Atoi(dataType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid data type"})
		}
		if !models.ValidDataType(flagType) {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamFlagType.Error()})
		}
		name := c.Params("name")
		flag, err := flagService.GetFlag(c.Context(), name, flagType)
		if err != nil {
			code := 0
			if errors.Is(err, service.ErrServiceNotFound) {
				code = fiber.StatusNotFound
			} else {
				code = fiber.StatusInternalServerError
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(flag)
	}

}

// Получить все флаги
func RetrieveListOfFlags(flagService *service.FlagService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		dataType := c.Params("data_type")
		flagType, err := strconv.Atoi(dataType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamFlagType.Error()})
		}
		if !models.ValidDataType(flagType) {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamFlagType.Error()})
		}

		flags, err := flagService.ListFlags(c.Context(), nil, flagType)
		if err != nil {
			code := 0
			if errors.Is(err, service.ErrServiceFlagsNotFound) {
				code = fiber.StatusNotFound
			} else {
				code = fiber.StatusInternalServerError
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(flags)
	}
}

// Получить все флаги
func RetrieveListOfFlagsByNames(flagService *service.FlagService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		dataType := c.Params("data_type")
		flagType, err := strconv.Atoi(dataType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamFlagType.Error()})
		}
		if !models.ValidDataType(flagType) {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamFlagType.Error()})
		}

		deserialize := deserializer.NewLisFlagNameDecode()
		if err := deserialize.Decode(c); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		flagsName, ok := deserialize.SliceOfFlags()
		if !ok {
			return c.Status(400).JSON(fiber.Map{"error": ErrServiceSliceOfFlagsNamesIsemty})
		}

		flags, err := flagService.ListFlags(c.Context(), flagsName, flagType)
		if err != nil {
			code := 0
			if errors.Is(err, service.ErrServiceFlagsNotFound) {
				code = fiber.StatusNotFound
			} else {
				code = fiber.StatusInternalServerError
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(flags)
	}
}

// Создать флаг
func NewFlag(flagService *service.FlagService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		deserialize, _ := deserializer.NewFlagDecode(models.FullFlagData)
		if err := deserialize.Decode(c); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		flag, ok := deserialize.FlagModel()
		if !ok {
			return c.Status(400).JSON(fiber.Map{"error": deserializer.ErrFlagDecodeModel.Error()})
		}

		if err := flagService.CreateFlag(flag); err != nil {
			code := 0
			if errors.Is(err, service.ErrServiceAlreadyExists) {
				code = fiber.StatusConflict
			} else {
				code = fiber.StatusInternalServerError
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(201).JSON(flag)
	}
}

// Обновить флаг
func UpdateFlagByNameAndType(flagService *service.FlagService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		dataType := c.Params("data_type")
		flagType, err := strconv.Atoi(dataType)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamFlagType.Error()})
		}
		if !models.ValidDataType(flagType) {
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
			return c.Status(400).JSON(fiber.Map{"error": ErrFlagNameMismatch.Error()})
		}

		if err := flagService.UpdateFlag(c.Context(), newFlag, flagType); err != nil {
			code := 0
			if errors.Is(err, service.ErrServiceNotFound) {
				code = fiber.StatusNotFound
			} else {
				code = fiber.StatusInternalServerError
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(newFlag)
	}
}

// Удалить флаг
func DeleteFlagByName(flagService *service.FlagService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		name := strings.TrimSpace(c.Params("name"))
		if name == "" {
			return c.Status(400).JSON(fiber.Map{"error": ErrParamName.Error()})
		}
		if err := flagService.DeleteFlag(c.Context(), name); err != nil {
			code := 0
			if errors.Is(err, service.ErrServiceNotFound) {
				code = fiber.StatusNotFound
			} else {
				code = fiber.StatusInternalServerError
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		}
		return c.SendStatus(200)
	}
}
