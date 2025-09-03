# feature-flags-1

Задача сервиса, создание, чтение, изменение, удаление  Feature Flags.

Сервис построенный по технологии REST API

#### Tech stack:
* go 1.24.4 Postgres, jackc/pgx, reform.v1, migrate/v4, golang-lru/v2, fiber/v2, go-playground/validator/v10, caarlos0/env/v11, joho/godotenv, linux

```txt
├── config/
│   └── config.go
├── deserializer/
│   ├── fkag_deserializer.go
│   └── list_of_flags_name.go
├── lib/
│   └── validate
│       └── validate.go
├── migrations/
│   └── migrations.go
├── models/
│   └── flag.go
│       └── flag_reform.go //go generate
├── pkg/
│   └── utils
│       └── utils.go
├── service
│   ├── flag_compute.go
│   └── flag_service.go
├── sql/
│   └── migrations/
│       ├── 001_create_table_flags.down.sql
│       └── 001_create_table_flags.up.sql
├── transport/
│   ├── routes.go
│   └── transport.go
├── .env
├── .gitignore
├──  README.md
├── go.mod
├── go.sum
```
 

Максимально простой CRUD с минимальным использование абстракции.
### Таблица sql
```sql
CREATE TABLE IF NOT EXISTS public.flags (
    flag_name      TEXT                        NOT NULL,
    enable         BOOLEAN                     NOT NULL,
    data           JSONB                       NOT NULL,
    default_data   JSONB                       NOT NULL,
    active_from    TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    created_user   TEXT                        NOT NULL,
    created_at     TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    updated_at     TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    CONSTRAINT flags_pkey PRIMARY KEY (flag_name),   
    CONSTRAINT uniq_flags_flag_name UNIQUE (flag_name)
);
```
### Важные детали
Мы можем получать данные флага или его части.
```go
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

type FlagDefaultData struct {
   FlagName    string          `reform:"flag_name,pk" json:"flag_name" validate:"required,noSpaceBeginEnd"`
   Enable      bool            `reform:"enable" json:"enable" validate:"required"`
   DefaultData json.RawMessage `reform:"default_data" json:"default_data" validate:"required,json"`
   ActiveFrom  time.Time       `reform:"active_from" json:"active_from" validate:"required"`
   UpdatedAt   time.Time       `reform:"updated_at" json:"updated_at" validate:"required"`
}

type FlagData struct {
   FlagName   string          `reform:"flag_name,pk" json:"flag_name" validate:"required,noSpaceBeginEnd"`
   Enable     bool            `reform:"enable" json:"enable" validate:"required"`
   Data       json.RawMessage `reform:"data" json:"data" validate:"required,json"`
   ActiveFrom time.Time       `reform:"active_from" json:"active_from" validate:"required"`
   UpdatedAt  time.Time       `reform:"updated_at" json:"updated_at" validate:"required"`
}
```
Идея: сократить сетевой трафик, путем передачи необходимых для работы частей флага.

```go
// данные метки определяют какой тип данных мы ожидаем, или от нас ожидают
// работает как на get так и на put
// новый флаг - всегда создается через type Flag struct
const (
	StandartFlagData = iota + 1 // работаем с форматом FlagData
	DefaultFlagData             // FlagDefaultData
	FullFlagData                // Flag
)
func ValidDataType(dataType int) bool // проверяем метку
```

### Сущности
#### /config/config.go
```go
// получение данных из .env файла
type Config struct {
  DB         DataBaseConfig  `envPrefix:"DB_"`
  Cache      CacheLRUConfig  `envPrefix:"LRU_"`
  Migrations MigrationConfig `envPrefix:"MIGRATION_"`
  Server     ServerConfig    `envPrefix:"SRV_"`
}

// создаем объект Config вызываем метод parce, проводим валидацию с помощью validate.CheckObject (подробнее lib/validate/validate.go)
func NewConfig(pathToEnv string) (*Config, error)

// полчение данных из .env с помощью
// "github.com/caarlos0/env/v11"
// "github.com/joho/godotenv"
func (cfg *Config) parse(pathToEnv string) error

// содержит также 
DataBaseConfig
CacheLRUConfig
MigrationConfig
ServerConfig
```

#### /models/flag.go
```go
// создание Flag, и проверка на корректность его создания
// идея, можем лы мы сейчас создать Flag, или доджны быть соблюдены какие-либо условия в объекте, создающем Flag
type FlagConstructor interface {
	FlagModel() (*Flag, bool)
}
```

#### /migrations/migrations.go
```go
// простая реализация миграции
type Migration struct {
	conn   *sql.DB
	config *pgx.Config

	driverName string
	dbURL      string

	pathToMigrate string // путь к файлам миграции
}

func NewMigration(cfg *config.MigrationConfig) *Migration

// создаем соединение с помощью func (m *Migration) createConnect() error,
// проверяем ping, вызываем метод func (m *Migration) migrateSQL() error
func (m *Migration) Up(ctx context.Context) error

// получаем соединение к бд, передаем его в [m], чтобы потом закрыть в func (m *Migration) Up(ctx context.Context) error
func (m *Migration) createConnect() error

// делаем driver из pgx.WithInstance
// миграцию migrate.NewWithDatabaseInstance
// производим миграцию с помощью migrate.Up()
func (m *Migration) migrateSQL() error
```

#### /servie/flag_service.go
```go
// выполняет слой сервиса и базы(максимально все просто)
type FlagService struct {
	db    *reform.DB
	cache *expirable.LRU[string, models.Flag]
}
// Методы

// Берем данные и кеш, если нет идем в базу, если нет логируем ошибку, передаем шаблонную (не раскрываем внутренние данные о сервисе) ошибку
// если мы нашли Flag, в горутине пишем в кеш, далее по типу flagType создаем ответ используя функцию фабрику
func (s *FlagService) GetFlag(ctx context.Context, name string, flagType int) (any, error)

// пишем флаг в базу, проверяем ошибки, логируем если нужно
func (s *FlagService) CreateFlag(flag *models.Flag) error

// идем в кеш, за флагом, если нет идем в базу, если нашли обновляем данные из бд с помошью функии setUpdateFields
// если данные обновлены, в горутине удаляем из кеша по имени флага старые данные
func (s *FlagService) UpdateFlag(ctx context.Context, newFlag *models.Flag, flagType int) error

// обнволяет поля oldFlag из newFlag по типу flagType 
func setUpdateFields(oldFlag, newFlag *models.Flag, flagType int) error

// идем в базу и удаляем флаг по имени, ошибки логируем, если удаление успешное идем чистить кеш в горутине
func (s *FlagService) DeleteFlag(ctx context.Context, name string) error 

// получение всего списка флагов или по именам флагов
// flagsName == nil все флаги  SelectAllFrom(models.FlagTable, "")
// flagsName != nil флаги по именам FindAllFrom(models.FlagTable, "flag_name", args...)
// если нет ошибок создаем из ответа массив указателей(содержит 2 json - непредсказуемый размер) на флаги  
// далее в  горутине пишем все флаги в кеш (здесь горутина нужна)
// вызываем фабрику для создания массивов флагов (большой пласт асинхронного кода подробнее sservice/flag_compute.go)
func (s *FlagService) ListFlags(ctx context.Context, flagsName []string, flagType int) ([]any, error)
```

#### /transport/transport.go
```go
// обертка для *fiber.App
type Transport struct {
	app *fiber.App
}

// делаем пути для сервиса
func (t *Transport) Routes(flagService *service.FlagService)
```

#### /transport/router.go
```go
// логика обработки запроса и передачи ответа
// в каждой функции получаем запрос или параметры или все вместе, валидирем, отдаем в сервис, если ошибка, выбираем код для ответа, отправляем ответ
func RetrieveTypeOfFlagByNameAndType(flagService *service.FlagService) fiber.Handler
func RetrieveListOfFlags(flagService *service.FlagService) fiber.Handler
func RetrieveListOfFlagsByNames(flagService *service.FlagService) fiber.Handler
func NewFlag(flagService *service.FlagService) fiber.Handler
func UpdateFlagByNameAndType(flagService *service.FlagService) fiber.Handler
func DeleteFlagByName(flagService *service.FlagService) fiber.Handler
```

#### /deserializer/fkag_deserializer.go
```go
// логика получени данных из запроса, и создание Flag
type FlagDecode interface {
	Decode(c *fiber.Ctx) error
	models.FlagConstructor
}

// фабрика для получения конкретного объекта реализующего FlagDecode
func NewFlagDecode(flagType int) (FlagDecode, error)
```

#### /deserializer/list_of_flags_name.go
```go
// список имен флагов для ответа полученных из Request
// реализует type FlagDecode interface 
type LisFlagNameDecode struct {
	FlagNames []string `json:"flag_names" validate:"required,not_empty_slice"`
	decoded   bool     `json:"-" validate:"-"` // защита от вызова SliceOfFlags до Decode
}

func NewLisFlagNameDecode() *LisFlagNameDecode

// получение имен флагов после func (lf *LisFlagNameDecode) Decode(c *fiber.Ctx) error
// с проверкой, были ли получены данные запроса
func (lf *LisFlagNameDecode) SliceOfFlags() ([]string, bool)
```

#### /lib/validate/validate.go
```go 
// почему глобальная переменная, удобство, не нужно трать время на создание объекта при каждой валидации, и все в одном месте и понятно, экономит время

// хранит теги и функции для проверки при использовании validate:"some"
var validate *validator.Validate

// задаем свойсва в var validate *validator.Validatee 
func NewValidate() error

// валидация объекта
func CheckObject(obj any) error 
```


### Curl

#### create with updated_at
```http request
curl -X POST http://localhost:8000/flags \
  -H "Content-Type: application/json" \
  -H "Accept: application/json" \
  -d '{
    "flag_name": "newFeatureBeta",
    "enable": true,
    "data": {"rollout": 0.5, "regions": ["us", "eu"]},
    "default_data": {"rollout": 0.1},
    "active_from": "2025-09-01T00:00:00Z",
    "created_user": "admin@example.com",
    "created_at": "2025-09-03T12:00:00Z",
    "updated_at": "2025-09-03T12:00:00Z"
  }'
````

#### create with updated_at
```http request
curl -X POST http://localhost:8000/flags \
  -H "Content-Type: application/json" \
  -H "Accept: application/json" \
  -d '{
    "flag_name": "newFeatureBeta1",
    "enable": true,
    "data": {"rollout": 0.5, "regions": ["us", "eu"]},
    "default_data": {"rollout": 0.1},
    "active_from": "2025-09-01T00:00:00Z",
    "created_user": "admin@example.com",
    "created_at": "2025-09-03T12:00:00Z",
    "updated_at": "2025-09-03T12:00:00Z"
  }'
```

#### getByName
```http request
curl http://127.0.0.1:8000/flags/newFeatureBeta/3
```

#### update data
```http request
curl -X PUT http://localhost:8000/flags/newFeatureBeta/1 \
  -H "Content-Type: application/json" \
  -d '{
    "flag_name": "newFeatureBeta",
    "enable": true,
    "data": {"threshold": 400, "timeout": "40s"},
    "active_from": "2025-04-05T10:00:00Z",
    "updated_at": "2025-04-05T10:00:00Z"
}'
```

#### update default_data
```http request
curl -X PUT http://localhost:8000/flags/newFeatureBeta/2 \
  -H "Content-Type: application/json" \
  -d '{
    "flag_name": "newFeatureBeta",
    "enable": true,
    "default_data": {"threshold": 400, "timeout": "40s"},
    "active_from": "2025-04-05T10:00:00Z",
    "updated_at": "2025-04-05T10:00:00Z"
}'
```

#### getByName
```http request
curl http://127.0.0.1:8000/flags/newFeatureBeta/3
```

#### get list pf flags
```http request
curl http://localhost:8000/flags/1
```

#### get list of flags by names
```http request
curl -X POST http://localhost:8000/flags/1      -H "Content-Type: application/json"      -d '{
"flag_names": ["newFeatureBeta", "alien", "newFeatureBeta3"]
}'
```