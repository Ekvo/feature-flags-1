package service

import (
	"context"
	"errors"
	"feature-flags-1/models"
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
	flag, ok := s.cache.Get(name)
	if !ok {
		flag = &models.Flag{}
		if err := s.db.WithContext(ctx).FindByPrimaryKeyTo(flag, name); err != nil {
			return nil, err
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
func (s *FlagService) UpdateFlag(ctx context.Context, newFlag *models.Flag, flagType int) error {
	oldFlag, ok := s.cache.Get(newFlag.FlagName)
	if !ok {
		oldFlag = &models.Flag{}
		if err := s.db.WithContext(ctx).FindByPrimaryKeyTo(oldFlag, newFlag.FlagName); err != nil {
			return err
		}
	}

	if err := setUpdateFields(oldFlag, newFlag, flagType); err != nil {
		return err
	}

	if err := s.db.WithContext(ctx).Update(oldFlag); err != nil {
		return err
	}

	go func() {
		select {
		case <-ctx.Done():
			return
		default:
			s.cache.Remove(oldFlag.FlagName)
		}
	}()

	return nil
}

var ErrInternalError = errors.New("internal error")

func setUpdateFields(oldFlag, newFlag *models.Flag, flagType int) error {
	switch flagType {
	case StandartFlagData:
		oldFlag.Data = newFlag.Data // JSONB как байты
	case DefaultFlagData:
		oldFlag.DefaultData = newFlag.DefaultData
	default:
		return ErrInternalError
	}
	oldFlag.Enable = newFlag.Enable
	oldFlag.ActiveFrom = newFlag.ActiveFrom
	oldFlag.UpdatedAt = newFlag.UpdatedAt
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

// ListFlags возвращает все флаги
func (s *FlagService) ListFlags(ctx context.Context, flagType int) ([]any, error) {
	//view, err := getView(flag)
	//if err != nil {
	//	return nil, err
	//}

	flags, err := s.db.WithContext(ctx).SelectAllFrom(models.FlagTable, "")
	if err != nil {
		return nil, err
	}
	listOfFlags := make([]*models.Flag, len(flags))
	for i, f := range flags {
		listOfFlags[i] = f.(*models.Flag)
	}

	go func() {
		for _, flag := range listOfFlags {
			select {
			case <-ctx.Done():
				return
			default:
				s.cache.Add(flag.FlagName, flag)
			}
		}
	}()

	response, err := s.listFlagFactory(ctx, listOfFlags, flagType, 1)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (s *FlagService) listFlagFactory(ctx context.Context, flags []*models.Flag, flagType, numbeOfWorkers int) ([]any, error) {
	response := make([]any, 0, len(flags))

	for flagForResponse := range flagFanin(
		ctx,
		flagFanout(ctx, flags, numbeOfWorkers),
		flagType,
	) {
		if flagForResponse.err != nil {
			return nil, flagForResponse.err
		}
		response = append(response, flagForResponse.res)
	}

	return response, nil
}

//func getView(flag int) (reform.View, error) {
//	var view reform.View
//	switch flag {
//	case StandartFlagData:
//		view = models.FlagDataTable
//	case DefaultFlagData:
//		view = models.FlagDefaultDataTable
//	case FullFlagData:
//		view = models.FlagTable
//	default:
//		return nil, errors.New("invalid flag")
//	}
//	return view, nil
//}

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
