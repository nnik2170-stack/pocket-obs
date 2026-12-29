# Сборка Pocket OBS

В корне репозитория находятся сервер на Go, панель `ui.html`, скрипт автозапуска `PocketOBS.lua` и два локальных декодера QR. Сервер встраивает эти файлы и `LICENSES.txt` в EXE при сборке.

## Windows x64

Установи [Go](https://go.dev/dl/) версии 1.25.5 или совместимой более новой версии. Открой PowerShell в корне проекта.

```powershell
go mod verify
go test ./...
go vet ./...
go build -trimpath -ldflags="-s -w -H windowsgui" -o PocketOBS_Studio_0.6.0.exe .
```

Это авторская сборка без встроенных Client ID. Для локального управления OBS они не нужны. При установке авторская версия заменяет установленный экземпляр Pocket OBS текущего пользователя.

## Сборка с интеграциями

1. Зарегистрируй собственные приложения в [Twitch](https://dev.twitch.tv/console/apps/create) и [DonationAlerts](https://www.donationalerts.com/application/clients). Адрес возврата для обоих сервисов — `http://localhost:17891/auth`.
2. В панели ПК открой **Для автора · выпуск установщика** и введи только публичные Client ID. Их можно будет прочитать в установщике. Не вставляй Client Secret, пароли и токены.
3. Нажми **Сохранить для проверки** и проверь вход. Twitch запрашивает `chat:read` и `channel:manage:broadcast`, DonationAlerts — `oauth-user-show` и `oauth-donation-index`.
4. Нажми **Собрать EXE для пользователей**. Браузер скачает `PocketOBS_Setup.exe`. Для релиза добавь версию в имя файла и проверь установку в отдельном профиле Windows.

## Тесты

В Linux используй только тестовые данные. Заглушка для тестов не шифрует настройки. Для проверки интерфейса нужны Python, Playwright, websockets и совместимый Chromium по пути `/tmp/chromium`.

```bash
go test ./...
go vet ./...
go build -o check .
python3 -m venv .venv
.venv/bin/python -m pip install playwright websockets
.venv/bin/python test.py
```

Тест запускает имитацию OBS и локальную панель, проверяет вход по QR, управление эфиром, сцены, микшер, жесты и разграничение доступа. Для проверки реальной трансляции и входа через сторонние сервисы нужен отдельный тест на Windows.
