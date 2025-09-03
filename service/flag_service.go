package service

import (
	"context"
	"errors"
	"feature-flags-1/models"
	"feature-flags-1/pkg/utils"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"gopkg.in/reform.v1"
)

var (
	ErrServiceInternalError = errors.New("internal error")
	ErrServiceNotFound      = errors.New("not found")
	ErrServiceAlreadyExists = errors.New("already exists")
	ErrServiceFlagsNotFound = errors.New("flags not found")
)

// сервис для работы с базой и кешем
type FlagService struct {
	db    *reform.DB
	cache *expirable.LRU[string, models.Flag]
}

func NewFlagService(db *reform.DB, cache *expirable.LRU[string, models.Flag]) *FlagService {
	return &FlagService{
		db:    db,
		cache: cache,
	}
}

// GetFlag возвращает флаг по имени
func (s *FlagService) GetFlag(ctx context.Context, name string, flagType int) (any, error) {
	const op = `service.GetFlag`

	flag, ok := s.cache.Get(name)
	if !ok {
		if err := s.db.WithContext(ctx).FindByPrimaryKeyTo(&flag, name); err != nil {
			utils.LogMessage(op+`.FindByPrimaryKeyTo`, err.Error())
			if errors.Is(err, reform.ErrNoRows) {
				return nil, ErrServiceNotFound
			}
			return nil, ErrServiceInternalError
		}
		// впринципе можно и без горутин, но они дешевые, так что добавил
		go func() {
			select {
			case <-ctx.Done():
				return
			default:
				s.cache.Add(name, flag)
			}
		}()
	}

	resFlag, err := models.FlagFactory(&flag, flagType)
	if err != nil {
		utils.LogMessage(op+`.FindByPrimaryKeyTo`, err.Error())
		return nil, ErrServiceInternalError
	}

	return resFlag, nil
}

// CreateFlag создает новый флаг
func (s *FlagService) CreateFlag(flag *models.Flag) error {
	const op = `service.CreateFlag`

	err := s.db.Insert(flag)
	if err != nil {
		utils.LogMessage(op+`.Insert`, err.Error())
		return ErrServiceAlreadyExists
	}

	return nil
}

// UpdateFlag обновляет существующий флаг
func (s *FlagService) UpdateFlag(ctx context.Context, newFlag *models.Flag, flagType int) error {
	const op = `service.UpdateFlag`

	// Важно, можно сделать через 1 запрос с RETURNING flag_name
	// оставил с 2 запросами, чтобы не ломать стиль кода, да  и интересно узнать твое мнение

	oldFlag, ok := s.cache.Get(newFlag.FlagName)
	if !ok {
		if err := s.db.WithContext(ctx).FindByPrimaryKeyTo(&oldFlag, newFlag.FlagName); err != nil {
			utils.LogMessage(op+`.FindByPrimaryKeyTo`, err.Error())
			if errors.Is(err, reform.ErrNoRows) {
				return ErrServiceNotFound
			}
			return ErrServiceInternalError
		}
	}

	if err := setUpdateFields(&oldFlag, newFlag, flagType); err != nil {
		utils.LogMessage(op+`.setUpdateFields`, err.Error())
		return ErrServiceInternalError
	}

	if err := s.db.WithContext(ctx).Update(&oldFlag); err != nil {
		utils.LogMessage(op+`.setUpdateFields`, err.Error())
		return ErrServiceInternalError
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

// обновляем данные по типу
func setUpdateFields(oldFlag, newFlag *models.Flag, flagType int) error {
	switch flagType {
	case models.StandartFlagData:
		oldFlag.Data = newFlag.Data
	case models.DefaultFlagData:
		oldFlag.DefaultData = newFlag.DefaultData
	default:
		return models.ErrInvalidTypeOfFlag
	}
	oldFlag.Enable = newFlag.Enable
	oldFlag.ActiveFrom = newFlag.ActiveFrom
	oldFlag.UpdatedAt = newFlag.UpdatedAt
	return nil
}

// DeleteFlag удаляет флаг по имени
func (s *FlagService) DeleteFlag(ctx context.Context, name string) error {
	const op = `service.DeleteFlag`

	flag := &models.Flag{FlagName: name}
	if err := s.db.WithContext(ctx).Delete(flag); err != nil {
		utils.LogMessage(op+`.Delete`, err.Error())
		if errors.Is(err, reform.ErrNoRows) {
			return ErrServiceNotFound
		}
		return ErrServiceInternalError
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
func (s *FlagService) ListFlags(ctx context.Context, flagsName []string, flagType int) ([]any, error) {
	const op = `service.ListFlags`

	// не знаю как лучше Этот блок с вопросом
	// если flagsName!=nil здесь нужно реализовать взятие из кеша, и поштучно вычитать из flagsName
	// при flagsName==nil нужно создать массив и записывать полученные флаги, потом делаем WHERE NOT IN
	// или все всегда из базы

	var flags []reform.Struct
	var err error

	if flagsName == nil {
		flags, err = s.db.WithContext(ctx).SelectAllFrom(models.FlagTable, "")
	} else {
		args := make([]any, 0, len(flagsName))
		for _, name := range flagsName {
			args = append(args, name)
		}
		flags, err = s.db.WithContext(ctx).FindAllFrom(models.FlagTable, "flag_name", args...)
	}

	if err != nil {
		utils.LogMessage(op+`.SelectAllFrom`, err.Error())
		if errors.Is(err, reform.ErrNoRows) {
			return nil, ErrServiceFlagsNotFound
		}
		return nil, ErrServiceInternalError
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
				s.cache.Add(flag.FlagName, *flag)
			}
		}
	}()

	response, err := s.listFlagFactory(ctx, listOfFlags, flagType, 5)
	if err != nil {
		utils.LogMessage(op+`.listFlagFactory`, err.Error())
		if errors.Is(err, context.Canceled) {
			return nil, err
		}
		return nil, ErrServiceInternalError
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
