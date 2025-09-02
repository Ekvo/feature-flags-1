package service

import (
	"errors"
	"feature-flags-1/models"
	"gopkg.in/reform.v1"
)

type FlagService struct {
	db *reform.DB
}

func NewFlagService(db *reform.DB) *FlagService {
	return &FlagService{db: db}
}

// GetFlag возвращает флаг по имени
func (s *FlagService) GetFlag(name string) (*models.Flag, error) {
	flag := &models.Flag{}
	err := s.db.FindByPrimaryKeyTo(flag, name)
	if err != nil {
		return nil, err
	}
	return flag, nil
}

// CreateFlag создает новый флаг
func (s *FlagService) CreateFlag(flag *models.Flag) error {
	return s.db.Insert(flag)
}

// UpdateFlag обновляет существующий флаг
func (s *FlagService) UpdateFlag(flag *models.Flag) error {
	err := s.db.Update(flag)
	return err
}

// DeleteFlag удаляет флаг по имени
func (s *FlagService) DeleteFlag(name string) error {
	flag := &models.Flag{FlagName: name}
	err := s.db.Delete(flag)
	return err
}

// ListFlags возвращает все флаги
func (s *FlagService) ListFlags() ([]*models.Flag, error) {
	flags, err := s.db.SelectAllFrom(models.FlagTable, "")
	if err != nil {
		return nil, err
	}
	result := make([]*models.Flag, len(flags))
	for i, f := range flags {
		result[i] = f.(*models.Flag)
	}
	return result, nil
}

// IsEnabled проверяет, включен ли флаг
func (s *FlagService) IsEnabled(name string) (bool, error) {
	flag, err := s.GetFlag(name)
	if errors.Is(err, reform.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return flag.Enable, nil
}
