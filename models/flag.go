// models/flag.go
//
//go:generate reform
package models

import (
	"encoding/json"
	"errors"
	"feature-flags-1/lib/validate"
	"feature-flags-1/pkg/utils"
	"github.com/gofiber/fiber/v2"
	"time"
)

var ErrInvalidTypeOfFlag = errors.New("invalid type of flag")

type FlagConstructor interface {
	FlagModel() (*Flag, bool)
}

// определяем с каким типом флага работаем
const (
	StandartFlagData = iota + 1 // работаем с форматом FlagData
	DefaultFlagData             // FlagDefaultData
	FullFlagData                // Flag
)

func ValidDataType(dataType int) bool {
	return dataType == FullFlagData || dataType == DefaultFlagData || dataType == StandartFlagData
}

//reform:public.flags
type Flag struct {
	FlagName    string          `reform:"flag_name,pk" json:"flag_name" validate:"required,noSpaceBeginEnd"`
	Enable      bool            `reform:"enable" json:"enable" validate:"required"`
	Data        json.RawMessage `reform:"data" json:"data" validate:"required,json"`
	DefaultData json.RawMessage `reform:"default_data" json:"default_data" validate:"required,json"`
	ActiveFrom  time.Time       `reform:"active_from" json:"active_from" validate:"required"`
	CreatedUser string          `reform:"created_user" json:"created_user" validate:"required,email"`
	CreatedAt   time.Time       `reform:"created_at" json:"created_at" validate:"required"`
	UpdatedAt   time.Time       `reform:"updated_at" json:"updated_at" validate:"-"`
}

func (f *Flag) Decode(c *fiber.Ctx) error {
	if err := utils.DecodeJSON(c.Request(), f); err != nil {
		return err
	}

	if err := validate.CheckObject(f); err != nil {
		return err
	}

	return nil
}

func (f *Flag) FlagModel() (*Flag, bool) {
	if f.UpdatedAt.IsZero() {
		f.UpdatedAt = f.CreatedAt
	}
	return f, true
}

func FlagFactory(flag *Flag, flagType int) (any, error) {
	switch flagType {
	case StandartFlagData:
		return &FlagData{
			FlagName:   flag.FlagName,
			Enable:     flag.Enable,
			Data:       flag.Data,
			ActiveFrom: flag.ActiveFrom,
			UpdatedAt:  flag.UpdatedAt,
		}, nil
	case DefaultFlagData:
		return &FlagDefaultData{
			FlagName:    flag.FlagName,
			Enable:      flag.Enable,
			DefaultData: flag.DefaultData,
			ActiveFrom:  flag.ActiveFrom,
			UpdatedAt:   flag.UpdatedAt,
		}, nil
	case FullFlagData:
		return flag, nil
	default:
		return nil, ErrInvalidTypeOfFlag
	}
}

//reform:public.flags
type FlagDefaultData struct {
	FlagName    string          `reform:"flag_name,pk" json:"flag_name" validate:"required,noSpaceBeginEnd"`
	Enable      bool            `reform:"enable" json:"enable" validate:"required"`
	DefaultData json.RawMessage `reform:"default_data" json:"default_data" validate:"required,json"`
	ActiveFrom  time.Time       `reform:"active_from" json:"active_from" validate:"required"`
	UpdatedAt   time.Time       `reform:"updated_at" json:"updated_at" validate:"required"`
}

func (f *FlagDefaultData) Decode(c *fiber.Ctx) error {
	if err := utils.DecodeJSON(c.Request(), f); err != nil {
		return err
	}

	if err := validate.CheckObject(f); err != nil {
		return err
	}

	return nil
}

func (f *FlagDefaultData) FlagModel() (*Flag, bool) {
	var flag Flag

	flag.FlagName = f.FlagName
	flag.Enable = f.Enable
	flag.DefaultData = f.DefaultData
	flag.ActiveFrom = f.ActiveFrom
	flag.UpdatedAt = f.UpdatedAt

	return &flag, true
}

//reform:public.flags
type FlagData struct {
	FlagName   string          `reform:"flag_name,pk" json:"flag_name" validate:"required,noSpaceBeginEnd"`
	Enable     bool            `reform:"enable" json:"enable" validate:"required"`
	Data       json.RawMessage `reform:"data" json:"data" validate:"required,json"`
	ActiveFrom time.Time       `reform:"active_from" json:"active_from" validate:"required"`
	UpdatedAt  time.Time       `reform:"updated_at" json:"updated_at" validate:"required"`
}

func (f *FlagData) Decode(c *fiber.Ctx) error {
	if err := utils.DecodeJSON(c.Request(), f); err != nil {
		return err
	}

	if err := validate.CheckObject(f); err != nil {
		return err
	}

	return nil
}

func (f *FlagData) FlagModel() (*Flag, bool) {
	var flag Flag

	flag.FlagName = f.FlagName
	flag.Enable = f.Enable
	flag.Data = f.Data
	flag.UpdatedAt = f.UpdatedAt

	return &flag, true
}

// TableName returns the table name.
func (Flag) TableName() string {
	return "public.flags"
}

//// BeforeInsert sets CreatedAt before inserting a new record.
//func (f *Flag) BeforeInsert() error {
//	if f.CreatedAt.IsZero() {
//		f.CreatedAt = time.Now().UTC()
//	}
//	return nil
//}
//
//// BeforeUpdate sets CreatedAt if needed (optional).
//func (f *Flag) BeforeUpdate() error {
//	if f.CreatedAt.IsZero() {
//		f.CreatedAt = time.Now().UTC()
//	}
//	return nil
//}
