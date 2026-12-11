# 10.2. Конфигурация и секреты

Хардкодить настройки в коде - плохая практика. URL базы данных меняется между окружениями, пароли нельзя коммитить в git. Нужен удобный и безопасный способ управления конфигурацией.

---

## Уровни конфигурации

В реальных проектах конфиг читается из нескольких источников с приоритетом:

```
Переменные окружения  > Файл конфига (.yaml/.toml) > Значения по умолчанию
```

---

## Простой подход: только переменные окружения

Для небольших сервисов достаточно пакета `os` и библиотеки `envconfig` или `godotenv`:

```go
type Config struct {
    Port        int    `env:"PORT,default=8080"`
    DatabaseURL string `env:"DATABASE_URL,required"`
    LogLevel    string `env:"LOG_LEVEL,default=info"`
}

func LoadConfig() (*Config, error) {
    cfg := &Config{}
    if err := envconfig.Process("", cfg); err != nil {
        return nil, fmt.Errorf("конфиг: %w", err)
    }
    return cfg, nil
}
```

Теги `required` и `default` избавляют от ручной проверки каждой переменной.

---

## Viper: конфиг из нескольких источников

`github.com/spf13/viper` - стандарт де-факто для сложных конфигураций:

```go
import "github.com/spf13/viper"

func initConfig() {
    viper.SetDefault("port", 8080)
    viper.SetDefault("log.level", "info")

    viper.SetConfigName("config")   // ищет config.yaml / config.toml / config.json
    viper.SetConfigType("yaml")
    viper.AddConfigPath(".")
    viper.AddConfigPath("/etc/myservice/")

    viper.AutomaticEnv()            // переменные окружения перекрывают файл
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_")) // LOG_LEVEL > log.level

    if err := viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            log.Fatal(err) // файл есть, но сломан - это ошибка
        }
        // файл не найден - ок, используем env и defaults
    }
}
```

---

## Валидация конфига при старте

Конфиг нужно проверять сразу при старте, а не когда сервис уже принял трафик. Теги `validate` добавляются к `env`-тегам той же структуры - здесь для краткости показаны только они:

```go
type Config struct {
    Port        int    `validate:"min=1024,max=65535"`
    DatabaseURL string `validate:"required,url"`
    Workers     int    `validate:"min=1,max=100"`
}

func (c *Config) Validate() error {
    validate := validator.New()
    return validate.Struct(c)
}

func main() {
    cfg, err := LoadConfig()
    if err != nil {
        log.Fatal("Ошибка загрузки конфига:", err)
    }
    if err := cfg.Validate(); err != nil {
        log.Fatal("Невалидный конфиг:", err)
    }
    // теперь можно запускать сервис
}
```

---

## Секреты: чего нельзя делать

```
❌ Хранить пароли в .env файлах, которые попадают в git
❌ Передавать секреты через args командной строки (видны в ps aux)
❌ Логировать конфиг целиком (там могут быть пароли)
✅ Переменные окружения (инжектируются K8s Secret или Vault Agent)
✅ Vault / AWS Secrets Manager / GCP Secret Manager
✅ Kubernetes Secrets (в продакшне лучше с Sealed Secrets или External Secrets)
```

Для работы с Vault:

```go
import "github.com/hashicorp/vault/api"

client, _ := api.NewClient(api.DefaultConfig())
secret, _ := client.Logical().Read("secret/data/myservice/db")
password := secret.Data["data"].(map[string]interface{})["password"].(string)
```

---

## Рабочий пример

```bash
cd example
DATABASE_URL=postgres://localhost/mydb go run main.go
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `10-production/10.2-config/tasks/`.

### Задание 1 - Конфиг с валидацией

В [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/10-production/10.2-config/tasks/task01/) есть сервис без конфига. Вынеси все настройки в структуру `Config`, читай из переменных окружения, добавь валидацию. Сервис должен не стартовать при невалидном конфиге с понятным сообщением об ошибке.

### Задание 2 - Несколько окружений

В [`tasks/task02/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/10-production/10.2-config/tasks/task02/) реализуй загрузку конфига из `config.yaml` с возможностью перекрыть любое значение через переменные окружения. В шаблоне уже лежат `config.dev.yaml` и `config.prod.yaml` - используй их. Выбор файла - через переменную `APP_ENV`.
