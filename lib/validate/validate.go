// данные ждя валидации
package validate

import (
	"github.com/go-playground/validator/v10"
	"reflect"
	"regexp"
	"time"
)

// хранит теги и функции для проверки при использовании validate:"some"
var validate *validator.Validate

// инициализация 'validate'
// решистрация тегов
func NewValidate() error {
	validate = validator.New()

	if err := registerIsStatus(); err != nil {
		return err
	}
	if err := registerIsPositiveNumber(); err != nil {
		return err
	}
	if err := registerIsRFC3339(); err != nil {
		return err
	}
	if err := registerNotEmptySlice(); err != nil {
		return err
	}
	//if err := registerIsLoggerHandler(); err != nil {
	//	return err
	//}
	//if err := registerIsLoggerLevel(); err != nil {
	//	return err
	//}

	return nil
}

// проверка объекта
func CheckObject(obj any) error {
	return validate.Struct(obj)
}

// для кастомных проверок
var (
	rgSpaces = regexp.MustCompile(`^\S+(?:\s+\S+)*$`)
	rgNumber = regexp.MustCompile("^0$|^[1-9]\\d*$")
)

// валидация для строки на наличие пробелов в начале и в конце (запрещены)
func registerIsStatus() error {
	//const op = "lib.validate.registerIsStatus"

	if err := validate.RegisterValidation("noSpaceBeginEnd", func(fl validator.FieldLevel) bool {
		field := fl.Field()

		if field.Kind() != reflect.String {
			return false
		}

		status := field.String()
		return rgSpaces.MatchString(status)
	}); err != nil {
		return err
	}

	return nil
}

// валидация для поля 'time.Time' на формат 'time.RFC3339'
func registerIsRFC3339() error {
	//const op = "lib.validate.registerIsRFC3339"

	if err := validate.RegisterValidation("isRFC3339", func(fl validator.FieldLevel) bool {
		field := fl.Field()

		if field.Kind() != reflect.String {
			return false
		}

		date := field.String()
		_, err := time.Parse(time.RFC3339, date)
		return err == nil
	}); err != nil {
		return err
	}

	return nil
}

// проверка на ноль и любое положительное число,
// множество нулей в начале (запрещены)
func registerIsPositiveNumber() error {
	//const op = "lib.validate.registerIsPositiveNumber"

	if err := validate.RegisterValidation("isPositiveNumber", func(fl validator.FieldLevel) bool {
		field := fl.Field()

		if field.Kind() != reflect.String {
			return false
		}

		number := field.String()
		return rgNumber.MatchString(number)
	}); err != nil {
		return err
	}

	return nil
}

func registerNotEmptySlice() error {
	if err := validate.RegisterValidation("not_empty_slice", func(fl validator.FieldLevel) bool {
		field := fl.Field()
		if field.Kind() != reflect.Slice ||
			field.Len() == 0 ||
			field.Index(0).Kind() != reflect.String {
			return false
		}

		sliceOfStr := field.Interface().([]string)
		for _, str := range sliceOfStr {
			if !rgSpaces.MatchString(str) {
				return false
			}
		}

		return true
	}); err != nil {
		return err
	}

	return nil
}

// валидация для строки на назначение 'slog.Level',
//func registerIsLoggerLevel() error {
//	//const op = "lib.validate.registerIsLoggerLevel"
//
//	if err := validate.RegisterValidation("isLogLevel", func(fl validator.FieldLevel) bool {
//		level := fl.Field().String()
//		return level == "info" || level == "error" || level == "warm" || level == "debug"
//	}); err != nil {
//		return err
//	}
//
//	return nil
//}

// проверка строки для получения 'slog.commonHandler'
//func registerIsLoggerHandler() error {
//	//const op = "lib.validate.registerIsLoggerLevel"
//
//	if err := validate.RegisterValidation("isLogHandler", func(fl validator.FieldLevel) bool {
//		level := fl.Field().String()
//		return level == "json" || level == "text"
//	}); err != nil {
//		return err
//	}
//
//	return nil
//}
