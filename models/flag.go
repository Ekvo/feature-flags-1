// models/flag.go
//
//go:generate reform
package models

import (
	"encoding/json"
	"time"
)

//reform:public.flags
type Flag struct {
	FlagName  string          `reform:"flag_name,pk" json:"flag_name"`
	Enable    bool            `reform:"enable" json:"enable"`
	Data      json.RawMessage `reform:"data" json:"data"`
	CreatedAt time.Time       `reform:"created_at" json:"created_at"`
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
