# 1.1. Среда и инструментарий

Для успешного обучения необходимо правильно и удобно для себя настроить рабочую среду.

Нам понадобится:
- GoLand или VS Code
- Go
- PostgreSQL
- Docker Desktop
- Postman

---

## Выбор редактора кода: VS Code против GoLand

**GoLand** - это как "сел и поехал".
Встроены отладчик, профилировщик, поддержка базы данных и мощный инструмент для изменения кода.

**VS Code** - легче, но нужно поставить официальное расширение Go (от Google).
После установки нажми `Ctrl+Shift+P` > `Go: Install/Update Tools` и выбери все инструменты.
Переход к определению заработает и без этого шага: расширение само установит `gopls` при первом запуске. Команда выше нужна, чтобы поставить остальные инструменты - отладчик `dlv` и линтеры.

---

## Установка компонентов

### Mac

Используем менеджер пакетов Homebrew - это "магазин приложений для терминала".

#### 1. Homebrew

Если его ещё нет, вставь это в терминал:

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

#### 2. Язык программирования Go

Зачем: Сборка кода, управление зависимостями (`go mod`), запуск тестов.

```bash
brew install go
```

Проверка: введи в терминале `go version`. Должна показаться версия 1.23 или новее.

Ссылка: [go.dev/dl](https://go.dev/dl) - если ставить вручную через `.pkg`.

#### 3. Инструмент для тестирования запросов: Postman

Go чаще всего используется для написания серверной части (программ, которые отвечают на запросы из интернета). Нам нужно чем-то отправлять эти запросы.

Зачем: Проверять работу твоих программных интерфейсов (`GET`/`POST` запросы) без написания отдельного сайта.

```bash
brew install --cask postman
```

Ссылка: [postman.com](https://www.postman.com)

#### 4. Контейнеры: Docker Desktop

Современный Go-разработчик не ставит базу данных прямо на Mac - он запускает её в контейнере (изолированном окружении).

Зачем: Чтобы запустить PostgreSQL или Redis одной командой, не засоряя систему.

```bash
brew install --cask docker
```

Ссылка: [docker.com](https://docker.com)

Важно: Для Mac на чипах M1/M2/M3/M4 выбирай версию "Apple Silicon".

#### 5. Редактор кода

**Вариант А: GoLand (удобно, но платно)**

Самый удобный редактор для Go. Он знает о языке всё: подсказывает ошибки на лету, сам поправляет импорты и делает идеальный рефакторинг (изменение структуры кода без изменения его поведения).

Плюсы: всё из коробки, лучший отладчик.
Минусы: платный (нужна зарубежная карта или корпоративная лицензия), тяжёлый.
Есть пробный период - нужно зарегистрироваться на сайте JetBrains.

```bash
brew install --cask goland
```

Ссылка: [jetbrains.com](https://jetbrains.com)

**Вариант Б: VS Code (лёгкий и бесплатный)**

Стандарт в отрасли. Работает быстро, полностью бесплатно.

Плюсы: бесплатно, огромное количество расширений.
Минусы: нужно настраивать руками. Обязательно установи расширение "Go" от Google.

```bash
brew install --cask visual-studio-code
```

Ссылка: [code.visualstudio.com](https://code.visualstudio.com)

---

### Windows

Забываем про установку через `.exe` прямо в систему. Ставим WSL2 с Ubuntu - это "компьютер внутри компьютера" с операционной системой Linux. Go идеально работает в таком окружении.

#### 1. Установка WSL2 и Ubuntu

Открой PowerShell от имени администратора и введи:

```powershell
wsl --install
```

После завершения перезагрузи компьютер.
После перезагрузки откроется консоль Ubuntu. Придумай логин и пароль (пароль при вводе не отображается - это нормально).

#### 2. Установка Go внутри WSL

Все команды теперь выполняем в терминале Ubuntu (не в PowerShell!).

Пакет `golang-go` из репозитория Ubuntu ставить не нужно: в Ubuntu 24.04 это старая версия 1.22, а курсу нужна 1.23 или новее. Ставим свежий Go из официального архива - та же установка, что в [главе 0](../../00-wsl-setup/), там каждый шаг объяснён:

```bash
sudo apt update
sudo apt install -y git curl ca-certificates
GO_VERSION="$(curl -fsSL https://go.dev/VERSION?m=text | head -n 1)"
GO_ARCH="$(dpkg --print-architecture)"
mkdir -p "$HOME/.local"
curl -fsSL "https://go.dev/dl/${GO_VERSION}.linux-${GO_ARCH}.tar.gz" -o /tmp/go.tar.gz
tar -xzf /tmp/go.tar.gz -C "$HOME/.local"
echo 'export PATH="$HOME/.local/go/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

Проверка: `go version` - должна показаться версия 1.23 или новее.

#### 3. Docker Desktop (версия для Windows)

Ставим обычный установщик на саму Windows, но он будет работать вместе с нашей Ubuntu.

Скачай и установи: [Docker Desktop для Windows](https://docker.com).
Важно: в настройках Docker (`Settings > Resources > WSL Integration`) включи галочку напротив своей Ubuntu. Теперь команда `docker` будет работать прямо из терминала Linux.

#### 4. VS Code и удалённая разработка

Это важный момент. VS Code стоит на Windows, а код лежит в Linux.

1. Установи VS Code для Windows
2. Установи расширение WSL (от Microsoft)
3. В левом нижнем углу VS Code нажми на синий значок `><` и выбери "Connect to WSL"
4. Внутри VS Code установи расширение Go (от Google) - оно предложит установить инструменты, нажимай "Install All"

#### 5. GoLand (через WSL)

Если используешь GoLand, он умеет работать с WSL из коробки.

Скачай [GoLand для Windows](https://jetbrains.com).
При создании проекта выбери тип `GOROOT: WSL (Ubuntu)`. Если редактор не нашёл Go сам, укажи путь к нему внутри Linux - `~/.local/go`.

**Почему мы не ставим Go просто в Windows?**

- **Сборка кода**: собирая код в WSL, ты сразу видишь, как он будет вести себя на сервере (серверы работают на Linux).
- **Скрипты**: в Go-проектах часто используют `Makefile` и `.sh`-скрипты. В Windows они не работают без лишних усилий, а в WSL работают как на обычном Linux.
- **Контейнеры**: в WSL они работают значительно быстрее и стабильнее.

---

### Linux

#### 1. Установка Go

**Вариант А: Быстрый (через Snap)**

Проще всего для Ubuntu: snap уже предустановлен и сам следит за обновлениями. В Mint и Debian snap нужно сначала включить - если этого не сделано, используй вариант Б.

```bash
sudo snap install --classic go
```

Плюс: обновляется автоматически.
Минус: иногда бывают проблемы с правами доступа к некоторым папкам.

**Вариант Б: Официальный (через архив)**

Если нужна конкретная версия (например, 1.23+) или Snap не подходит.

Скачай архив с [golang.org/dl](https://golang.org/dl), затем:

```bash
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.2x.x.linux-amd64.tar.gz
```

Добавь путь в `~/.bashrc` или `~/.zshrc`:

```bash
export PATH=$PATH:/usr/local/go/bin
```

Примени изменения: `source ~/.bashrc`

#### 2. Docker (движок и инструмент для запуска нескольких контейнеров)

В Linux Docker работает нативно и максимально быстро. Не используй Desktop-версию (она тяжёлая), ставь Docker Engine.

Пакеты `docker.io` и `docker-compose` из репозитория Ubuntu не подходят: Docker называет их неофициальными, а `docker-compose` - это устаревшая первая версия Compose без команды `docker compose`. Установи пакеты из репозитория Docker по [официальной инструкции](https://docs.docker.com/engine/install/ubuntu/):

```bash
sudo apt install docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo usermod -aG docker $USER  # чтобы не писать sudo перед каждой командой docker
```

Ссылка: [Инструкция по Docker для Linux](https://docs.docker.com/engine/install/)

#### 3. Инструменты (Postman и редактор)

```bash
sudo snap install postman
sudo snap install --classic code       # VS Code (не забудь расширение Go от Google)
sudo snap install --classic goland     # GoLand (подхватывает системный Go автоматически)
```

**Тонкий момент для Linux: куда Go ставит утилиты**

Когда ты устанавливаешь сторонние инструменты через `go install` (например, линтеры), они попадают в папку `~/go/bin`. Чтобы вызывать их из любого места в терминале, добавь это в конфиг своего оболочки:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

---

## Проверка установки

После установки выполни эти команды. Все три должны работать без ошибок:

```bash
go version    # покажет версию 1.23+
docker ps     # покажет пустой список контейнеров (не ошибку)
go env        # выведет все настройки Go (GOPATH, GOROOT и другие)
```

---

## Первые шаги: работа с проектом

### Где хранить свой код

Папка `~/go-course-wsl` - это сам курс. Ты обновляешь её командой `git pull`, поэтому свой код внутри неё не создавай. Для практики заведи отдельную папку:

```bash
mkdir -p ~/go-practice
cd ~/go-practice
```

Все проекты и задания из курса создавай внутри `~/go-practice`.

Ниже в этом разделе - объяснение с примерами. Их можно повторить для тренировки, но это не обязательно. Обязательная практика - в блоке «Задания» в конце урока.

### Создание модуля (один проект)

Забудь про папку `src`. Проект может лежать где угодно:

```bash
cd ~/go-practice
mkdir my-project && cd my-project
go mod init github.com/yourname/my-project
```

Появится файл `go.mod`. Это паспорт твоего проекта - в нём написано название модуля и версия Go.

`github.com/yourname/my-project` - это просто имя модуля. Вместо `yourname` можно написать свой ник на GitHub. Пока ты ничего не публикуешь, имя может быть любым, например просто `my-project`.

### Режим рабочего пространства (для нескольких проектов)

Если у тебя много маленьких проектов в одной папке (как на этом курсе), используй `go work`. Это позволит редактору видеть все проекты сразу, без ошибок в импортах.

Важно: `go work use` подключает только **существующие** папки, в которых уже есть свой `go.mod`. Поэтому сначала создаём модули, потом рабочее пространство:

```bash
cd ~/go-practice
mkdir go-school && cd go-school

mkdir lesson1 lesson2
(cd lesson1 && go mod init lesson1)
(cd lesson2 && go mod init lesson2)

go work init
go work use ./lesson1 ./lesson2
```

Команда в скобках `(cd lesson1 && go mod init lesson1)` заходит в папку, создаёт там `go.mod` и сама возвращается обратно.

Проверь результат:

```bash
cat go.work
```

Должно получиться примерно так (версия Go может отличаться):

```text
go 1.23

use (
	./lesson1
	./lesson2
)
```

Если забыть создать папку, будет ошибка:

```text
go: directory lesson1 does not exist
```

А если папка есть, но в ней нет `go.mod`, ошибки не будет: команда завершится успешно, но папку не подключит. Поэтому после `go work use` загляни в `go.work`.

Как это использовать на практике, разберём в задании 2.

### Магическая команда go mod tidy

Запомни её. Она удаляет лишние зависимости и скачивает недостающие. Запускай её каждый раз, когда копируешь чужой код или удаляешь библиотеки.

```bash
go mod tidy
```

---

## Задания

Все задания делай в папке `~/go-practice`.

### Задание 1 - Первая программа

Создай папку и модуль:

```bash
cd ~/go-practice
mkdir hello-go && cd hello-go
go mod init github.com/yourname/hello-go
code .
```

Откроется VS Code. Создай файл `main.go` и вставь в него:

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!")
}
```

Сохрани файл (`Ctrl+S`) и запусти в терминале:

```bash
go run .
```

Что должно получиться: в терминале появится `Hello, Go!`

Шаблон с подсказками: [`tasks/task01-hello`](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/01-intro/1.1-setup/tasks/task01-hello).

### Задание 2 - Рабочее пространство

Создай `go work` из двух модулей, где `module-a` вызывает функцию из `module-b`.

1. Создай папки и модули:

```bash
cd ~/go-practice
mkdir workspace && cd workspace
mkdir module-a module-b
(cd module-a && go mod init github.com/yourname/module-a)
(cd module-b && go mod init github.com/yourname/module-b)
```

2. Подключи оба модуля к рабочему пространству:

```bash
go work init
go work use ./module-a ./module-b
```

3. Открой папку в VS Code:

```bash
code .
```

4. Создай файл `module-b/hello.go` и напиши в нём функцию `SayHello`, которая возвращает строку с приветствием. Первая строка файла - `package moduleb`.

Имя функции начинается с большой буквы. В Go это значит, что функцию можно вызвать из другого пакета. Функции с маленькой буквы видны только внутри своего пакета.

5. Создай файл `module-a/main.go`, импортируй пакет `github.com/yourname/module-b` и напечатай результат `moduleb.SayHello()`.

6. Запусти:

```bash
cd module-a
go run .
```

Что должно получиться: программа печатает приветствие из `module-b`, без ошибок про импорт.

Шаблон с подсказками: [`tasks/task02-workspace`](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/01-intro/1.1-setup/tasks/task02-workspace).
