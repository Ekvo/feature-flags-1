package service

import (
	"context"
	"feature-flags-1/models"
	"sync"
)

// ЗАЧЕМ?
// хотел сделать с контекстом
// не знаю как часто и как много мы будем запрашивать флаги
// да и инересно узнатль, понимаю контекст или нет)

// разбрасываем по каналам флаги из массива, потом в воркерах == кол-ву каналов, запускам обработку, записываем в результирующий канал
// data->fanout->fanin->result

// flagComputeпарсим флаг, с провекркой на ctx
type flagCompute struct {
	res  any // DTO объект FlagDefaultData, FlagData, Flag
	flag *models.Flag
	err  error
}

// flagFanout распределяет флаги между несколькими каналами (воркерами) по круговому принципу (round-robin).
// Это позволяет параллельно обрабатывать флаги в нескольких горутинах.
func flagFanout(ctx context.Context, flags []*models.Flag, numbeOfWorkers int) []chan flagCompute {
	outs := make([]chan flagCompute, numbeOfWorkers)

	for i := 0; i < numbeOfWorkers; i++ {
		outs[i] = make(chan flagCompute)
	}

	go func() {
		defer func() {
			for i := 0; i < numbeOfWorkers; i++ {
				close(outs[i])
			}
		}()
		i := 0
		for _, flag := range flags {
			select {
			case <-ctx.Done():
				return
			default:
				i++
				i %= numbeOfWorkers
				select {
				case <-ctx.Done():
					return
				case outs[i] <- flagCompute{flag: flag}:
				}
			}
		}
	}()

	return outs
}

// flagFanin объединяет результаты из нескольких каналов в один выходной канал.
// Запускает воркеров для обработки каждого входного канала и ждёт завершения всех.
func flagFanin(ctx context.Context, in []chan flagCompute, flagType int) chan flagCompute {
	out := make(chan flagCompute)

	go func() {
		defer close(out)
		wg := &sync.WaitGroup{}

		for _, ch := range in {
			select {
			case <-ctx.Done():
				return
			default:
				wg.Add(1)
				go flagWorker(ctx, ch, out, flagType, wg)
			}
		}
		wg.Wait()
	}()
	return out
}

// flagWorker обрабатывает флаги из одного входного канала, преобразуя их в нужный тип данных.
// При ошибке или отмене контекста отправляет результат в выходной канал и завершает работу.
func flagWorker(ctx context.Context, in <-chan flagCompute, out chan<- flagCompute, flagType int, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			out <- flagCompute{err: ctx.Err()}
			return
		case flag, ok := <-in:
			if !ok {
				return
			}
			if flag.err != nil {
				out <- flag
				return
			}
			result := getFlagByType(ctx, flag, flagType)
			if result.err != nil {
				out <- result
				return
			}
			select {
			case <-ctx.Done():
				return
			case out <- result:
			}
		}
	}
}

// getFlagByType преобразует внутреннюю модель флага в один из публичных DTO-типов
// Выполняется асинхронно, чтобы не блокировать воркер; ожидание результата происходит через канал.
func getFlagByType(ctx context.Context, flagPrimary flagCompute, flaType int) flagCompute {
	res := make(chan any)

	go func() {
		defer close(res)
		flag := flagPrimary.flag
		switch flaType {
		case models.StandartFlagData:
			res <- &models.FlagData{
				FlagName:   flag.FlagName,
				Enable:     flag.Enable,
				Data:       flag.Data,
				ActiveFrom: flag.ActiveFrom,
				UpdatedAt:  flag.UpdatedAt,
			}

		case models.DefaultFlagData:
			res <- &models.FlagDefaultData{
				FlagName:    flag.FlagName,
				Enable:      flag.Enable,
				DefaultData: flag.DefaultData,
				ActiveFrom:  flag.ActiveFrom,
				UpdatedAt:   flag.UpdatedAt,
			}
		default:
			res <- flag
		}
	}()

	select {
	case <-ctx.Done():
		return flagCompute{err: ctx.Err()}
	case data := <-res:
		return flagCompute{res: data}
	}
}
