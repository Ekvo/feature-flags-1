// models/flag.go
//
//go:generate reform
package models

import (
	"encoding/json"
	"time"
)

type FlagResponse interface {
	Flag | FlagData | FlagDefaultData
}

//reform:public.flags
type Flag struct {
	FlagName    string          `reform:"flag_name,pk" json:"flag_name"`
	Enable      bool            `reform:"enable" json:"enable"`
	Data        json.RawMessage `reform:"data" json:"data"`
	DefaultData json.RawMessage `reform:"default_data" json:"default_data"`
	ActiveFrom  time.Time       `reform:"active_from" json:"active_from"`
	CreatedUser string          `reform:"created_user" json:"created_user"`
	CreatedAt   time.Time       `reform:"created_at" json:"created_at"`
	UpdatedAt   time.Time       `reform:"updated_at" json:"updated_at"`
}

//reform:public.flags
type FlagDefaultData struct {
	FlagName    string          `reform:"flag_name,pk" json:"flag_name"`
	Enable      bool            `reform:"enable" json:"enable"`
	DefaultData json.RawMessage `reform:"default_data" json:"default_data"`
	ActiveFrom  time.Time       `reform:"active_from" json:"active_from"`
	UpdatedAt   time.Time       `reform:"updated_at" json:"updated_at"`
}

//reform:public.flags
type FlagData struct {
	FlagName   string          `reform:"flag_name,pk" json:"flag_name"`
	Enable     bool            `reform:"enable" json:"enable"`
	Data       json.RawMessage `reform:"data" json:"data"`
	ActiveFrom time.Time       `reform:"active_from" json:"active_from"`
	UpdatedAt  time.Time       `reform:"updated_at" json:"updated_at"`
}

// TableName returns the table name.
func (Flag) TableName() string {
	return "public.flags"
}

// BeforeInsert sets CreatedAt before inserting a new record.
func (f *Flag) BeforeInsert() error {
	if f.CreatedAt.IsZero() {
		f.CreatedAt = time.Now().UTC()
	}
	return nil
}

// BeforeUpdate sets CreatedAt if needed (optional).
func (f *Flag) BeforeUpdate() error {
	if f.CreatedAt.IsZero() {
		f.CreatedAt = time.Now().UTC()
	}
	return nil
}
