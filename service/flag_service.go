package service

import (
	"context"
	"errors"
	"feature-flags-1/models"
	"github.com/hashicorp/golang-lru/v2"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"gopkg.in/reform.v1"
)

const (
	StandartFlagData = iota + 1
	DefaultFlagData
	FullFlagData
)

type FlagService struct {
	db    *reform.DB
	cache *expirable.LRU[string, *models.Flag]
}

func NewFlagService(db *reform.DB, cache *expirable.LRU[string, *models.Flag]) *FlagService {
	return &FlagService{
		db:    db,
		cache: cache,
	}
}

// GetFlag возвращает флаг по имени
func (s *FlagService) GetFlag(ctx context.Context, name string, flagType int) (any, error) {
	//flag := &models.Flag{}
	flag, ok := s.cache.Get(name)
	if !ok {
		if err := s.db.WithContext(ctx).FindByPrimaryKeyTo(flag, name); err == nil {
			return flag, nil
		}
		go func() {
			select {
			case <-ctx.Done():
				return
			default:
				s.cache.Add(name, flag)
			}
		}()
	}

	resFlag, err := flagFactory(flag, flagType)
	if err != nil {
		return nil, err
	}

	return resFlag, nil
}

func flagFactory(flag *models.Flag, flagType int) (any, error) {
	switch flagType {
	case StandartFlagData:
		return models.FlagData{
			FlagName:   flag.FlagName,
			Enable:     flag.Enable,
			Data:       flag.Data,
			ActiveFrom: flag.ActiveFrom,
			UpdatedAt:  flag.UpdatedAt,
		}, nil
	case DefaultFlagData:
		return &models.FlagDefaultData{
			FlagName:    flag.FlagName,
			Enable:      flag.Enable,
			DefaultData: flag.DefaultData,
			ActiveFrom:  flag.ActiveFrom,
			UpdatedAt:   flag.UpdatedAt,
		}, nil
	case FullFlagData:
		return flag, nil
	default:
		return nil, errors.New("invalid flag type")
	}
}

// CreateFlag создает новый флаг
func (s *FlagService) CreateFlag(flag *models.Flag) error {
	return s.db.Insert(flag)
}

// UpdateFlag обновляет существующий флаг
func (s *FlagService) UpdateFlag(ctx context.Context, flag *models.Flag) error {
	if err := s.db.WithContext(ctx).Update(flag); err != nil {
		return err
	}

	go func() {
		select {
		case <-ctx.Done():
			return
		default:
			s.cache.Remove(flag.FlagName)
		}
	}()

	return nil
}

// DeleteFlag удаляет флаг по имени
func (s *FlagService) DeleteFlag(ctx context.Context, name string) error {
	flag := &models.Flag{FlagName: name}
	if err := s.db.WithContext(ctx).Delete(flag); err != nil {
		return err
	}
	go func() {
		select {
		case <-ctx.Done():
			return
		default:
			s.cache.Remove(name)
		}
	}()

	return nil
}

func getView(flag int) (reform.View, error) {
	var view reform.View
	switch flag {
	case StandartFlagData:
		view = models.FlagDataTable
	case DefaultFlagData:
		view = models.FlagDefaultDataTable
	case FullFlagData:
		view = models.FlagTable
	default:
		return nil, errors.New("invalid flag")
	}
	return view, nil
}

// ListFlags возвращает все флаги
func (s *FlagService) ListFlags(ctx context.Context, flag int) ([]*models.Flag, error) {
	view, err := getView(flag)
	if err != nil {
		return nil, err
	}
	flags, err := s.db.WithContext(ctx).SelectAllFrom(models.FlagDataTable, "")
	if err != nil {
		return nil, err
	}
	result := make([]*models.Flag, len(flags))
	for i, f := range flags {
		result[i] = f.(*models.Flag)
	}
	return result, nil
}

//// IsEnabled проверяет, включен ли флаг
//func (s *FlagService) IsEnabled(name string) (bool, error) {
//	flag, err := s.GetFlag(name)
//	if errors.Is(err, reform.ErrNoRows) {
//		return false, nil
//	} else if err != nil {
//		return false, err
//	}
//
//	return flag.Enable, nil
//}
