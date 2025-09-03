package deserializer

import (
	"feature-flags-1/lib/validate"
	"feature-flags-1/models"
	"feature-flags-1/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

// получаем массив с именам флагов
// если мы хотим взять конкретные флаги из базы
type LisFlagNameDecode struct {
	FlagNames []string `json:"flag_names" validate:"required,not_empty_slice"`
	decoded   bool     `json:"-" validate:"-"` // защита от вызова SliceOfFlags до Decode
}

func NewLisFlagNameDecode() *LisFlagNameDecode {
	return &LisFlagNameDecode{}
}

func (lf *LisFlagNameDecode) Decode(c *fiber.Ctx) error {
	if err := utils.DecodeJSON(c.Request(), lf); err != nil {
		return err
	}

	if err := validate.CheckObject(lf); err != nil {
		return err
	}

	lf.decoded = true
	return nil
}

func (lf *LisFlagNameDecode) SliceOfFlags() ([]string, bool) {
	if !lf.decoded {
		return nil, false
	}
	flags := make([]string, len(lf.FlagNames))
	copy(flags, lf.FlagNames)
	return flags, true
}

func (lf *LisFlagNameDecode) FlagModel() (*models.Flag, bool) {
	return nil, false
}
