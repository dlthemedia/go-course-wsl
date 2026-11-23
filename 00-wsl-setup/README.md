# 0. Готовим компьютер (WSL2 + Ubuntu + Go + VS Code)

Сначала проверим, что уже установлено. Если инструмент есть и работает, переустанавливать его не нужно.

## Зачем нужны эти инструменты

- **WSL + Ubuntu** — Linux внутри Windows. В нём будем запускать Go так же, как на большинстве серверов.
- **Go** — язык программирования; его инструменты собирают и запускают наш код.
- **VS Code** — редактор, в котором будем писать код.
- **Git** — сохраняет историю изменений и помогает получать код курса.
- **Docker Desktop** — запускает базы данных и другие программы отдельно, чтобы не устанавливать их вручную в Windows.
- **PostgreSQL** — база данных. Позже запустим её в Docker, отдельно устанавливать в Windows не нужно.
- **Postman** — помогает отправлять тестовые запросы к нашим программам. Он понадобится, когда начнём писать сервер.

## 1. Проверяем, что уже есть

Откройте PowerShell в Windows и выполните команды по очереди:

```powershell
wsl --status
wsl --list --verbose
code --version
git --version
docker --version
docker compose version
```

Если команда вывела версию или список — соответствующая программа уже найдена. Если написано, что команда не распознана, её нужно установить.

Теперь откройте Ubuntu из меню «Пуск» и проверьте Go и Git внутри Linux:

```bash
go version
git --version
```

Важно: Go в Windows и Go в Ubuntu под WSL — две отдельные установки. Для этого курса проверяем Go именно в Ubuntu.

## 2. Устанавливаем WSL и Ubuntu, если их ещё нет

Если `wsl --list --verbose` уже показывает Ubuntu с версией `2`, переходите дальше.

Если Ubuntu нет, откройте PowerShell **от имени администратора** и выполните:

```powershell
wsl --install -d Ubuntu
```

Перезагрузите компьютер, если Windows попросит. При первом запуске Ubuntu придумайте имя пользователя и пароль. При вводе пароля символы не показываются — так и должно быть.

Если у Ubuntu в списке версия `1`, переключите её на WSL 2. Если имя отличается, например `Ubuntu-24.04`, подставьте имя из своего списка:

```powershell
wsl --set-version Ubuntu 2
```

## 3. Устанавливаем Git и Go в Ubuntu

Установите Git и инструменты для скачивания Go. Уже установленные пакеты Ubuntu повторно ставить не будет:

```bash
sudo apt update
sudo apt install -y git curl ca-certificates
```

Для курса нужна версия Go **1.23 или новее**. Если команда `go version` уже показывает такую версию, ничего устанавливать не нужно.

Если Go не найден или версия ниже 1.23, выполните в Ubuntu. Команды скачивают последнюю версию Go с официального сайта и устанавливают её в домашнюю папку:

```bash
GO_VERSION="$(curl -fsSL https://go.dev/VERSION?m=text | head -n 1)"
GO_ARCH="$(dpkg --print-architecture)"
mkdir -p "$HOME/.local"
curl -fsSL "https://go.dev/dl/${GO_VERSION}.linux-${GO_ARCH}.tar.gz" -o /tmp/go.tar.gz
tar -xzf /tmp/go.tar.gz -C "$HOME/.local"
echo 'export PATH="$HOME/.local/go/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

Проверьте версии:

```bash
git --version
go version
```

В строке Go должна быть версия `1.23` или новее.

## 4. Настраиваем VS Code

Если VS Code ещё не установлен, установите его для Windows с [официального сайта](https://code.visualstudio.com/).

В VS Code откройте раздел **Extensions** и установите расширение **WSL** от Microsoft. Затем в Ubuntu скачайте этот курс и откройте его:

```bash
cd ~
git clone https://github.com/dlthemedia/go-course-wsl.git
cd ~/go-course-wsl
code .
```

Откроется VS Code, подключённый к Ubuntu. В левом нижнем углу будет написано `WSL: Ubuntu`. Установите расширение **Go** от Go Team at Google. Затем нажмите `Ctrl+Shift+P`, найдите `Go: Install/Update Tools` и установите предложенные инструменты.

Курс лежит в `~/go-course-wsl`, а свой код будем хранить отдельно в `~/go-practice` (подробнее в уроке 1.1). Обе папки держите в Linux, а не в `/mnt/c`: там всё работает быстрее.

## 5. Настраиваем Docker

Если `docker --version` в PowerShell уже показал версию, откройте Docker Desktop и проверьте настройки ниже.

Если Docker не установлен, скачайте и установите [Docker Desktop для Windows](https://www.docker.com/products/docker-desktop/).

В Docker Desktop откройте **Settings**:

1. В **General** включите **Use the WSL 2 based engine**.
2. В **Resources → WSL Integration** включите свою Ubuntu.
3. Нажмите **Apply & Restart** и дождитесь запуска Docker Desktop.

В Ubuntu проверьте Docker:

```bash
docker --version
docker compose version
docker run hello-world
```

Последняя команда скачает небольшой тестовый образ и запустит его. Сообщение `Hello from Docker!` означает, что Docker работает.

Установите [Postman](https://www.postman.com/downloads/) для Windows или проверьте, что он уже есть в меню «Пуск». Он понадобится позже для проверки Go-сервера. Сейчас открывать Postman не нужно.

## 6. Проверяем Go на примере

Если курс уже скачан, откройте его в VS Code из Ubuntu:

```bash
cd ~/go-course-wsl
code .
```

Откройте встроенный терминал VS Code (**Terminal → New Terminal**) и выполните:

```bash
go run .
```

Должно появиться:

```text
Hello, Go!
```

Когда окружение готово, переходи к разделу [01-intro](../01-intro/1.1-setup/) — начнём изучать инструменты Go и работу с проектом.