# Pocket OBS

**Control OBS Studio from your phone without leaving your game.** Switch scenes, adjust audio levels and save the last two minutes of gameplay right from your mobile browser.

Pocket OBS runs on your Windows PC. Connect your phone to the same home network and scan the QR code on your PC. No mobile app or Pocket OBS account is required.

**[Download Pocket OBS for Windows x64](https://github.com/nnik2170-stack/pocket-obs/releases/download/v0.6.0/PocketOBS_Windows_0.6.0.zip)** · [Release notes](https://github.com/nnik2170-stack/pocket-obs/releases/tag/v0.6.0)

Extract `PocketOBS_Windows_0.6.0.zip` and run the installer. If you download from the release page, choose this ZIP under **Assets**. The **Source code** archives are for building the app yourself.

<p align="center">
  <img src="docs/scenes-en.png" width="320" alt="Pocket OBS on a phone showing a live preview, stream controls and four scenes with Break selected">
</p>

<p align="center"><em>Pocket OBS with sample data.</em></p>

## What you can do from your phone

| Feature | Controls |
| --- | --- |
| Stream | Preview the live scene, check elapsed time and confirm before starting or ending a stream. |
| Scenes | Switch between scenes set up in OBS. |
| Audio | Adjust game, Discord and microphone levels independently, mute sources and monitor audio meters. |
| Clips | Start the replay buffer and save recent gameplay to your PC. |
| Twitch | Read chat, check your viewer count and update the stream title. |
| DonationAlerts | View recent donations and messages. |
| Stream notes | Save a stream outline and timestamps on your PC. Connected devices can see your notes. Pocket OBS keeps them off Twitch. |

## Язык интерфейса

Вверху панели выбери English, Русский, Deutsch, 简体中文 или 日本語. По умолчанию включён английский. Выбор сохраняется в каждом браузере отдельно для текущего адреса панели.

## Первый запуск

1. Установи [OBS Studio](https://obsproject.com/) версии 28 или новее на ПК с Windows x64. Подключи ПК и телефон к одной доверенной домашней сети. ПК может быть подключён кабелем.
2. Распакуй архив релиза, запусти `PocketOBS_Setup_0.6.0.exe` и подтверди установку. Установщик не подписан. Контрольная сумма архива приведена в описании релиза.
3. Открой **Пуск → Pocket OBS**. Если браузер не открылся, перейди на [панель ПК](http://localhost:17891/#phone) с этого компьютера.
4. Запусти OBS. Если WebSocket выключен, закрой OBS, нажми **Включить WebSocket** в панели ПК и снова запусти OBS. Для ручного подключения открой **Источники звука и подключение** и укажи порт и пароль OBS WebSocket.
5. Наведи обычную камеру телефона на QR-код в разделе **Телефон** и открой ссылку. Для ручного входа открой на телефоне адрес под заголовком **Телефон** и введи код с ПК.
6. Проверь подключение до эфира. Переключи сцену с телефона и убедись, что она изменилась в OBS.

> **Доступ к панели.** Любой, у кого есть ссылка с кодом и доступ к сети, может управлять эфиром. Панель телефона использует HTTP в локальной сети. Не открывай порт 17892 в интернет. Не показывай окно с QR-кодом в эфире. Если код попал в кадр, нажми **Сменить код** на ПК и подключи телефон заново.

## Настройка

### Звук

Добавь в OBS два отдельных источника захвата звука приложений для игры и Discord. На ПК открой **Звук → Источники**, назначь три разных источника, включая микрофон, и сохрани настройки. Если в записи слышно эхо, проверь, не дублирует ли их общий звук рабочего стола.

<p align="center"><img src="docs/mixer-en.png" width="340" alt="Audio mixer with separate volume controls for the game, Discord and microphone"></p>

Ползунки меняют уровни в OBS. Громкость в наушниках регулируется отдельно в Windows.

### Клипы

Перед эфиром нажми на ПК **Настроить клипы · 120 с** и перезапусти OBS. На телефоне нажми **Запустить буфер**. Через две минуты нажми **Клип · 2 мин** и проверь сохранённый файл на ПК. Продолжительность зависит от времени работы буфера и доступной памяти.

### Автозапуск с OBS

Открой в OBS **Инструменты → Скрипты → +**. Вставь в адресную строку окна выбора файла путь ниже и выбери `PocketOBS.lua`.

```text
%APPDATA%\Microsoft\Windows\Start Menu\Programs\Pocket OBS
```

При запуске OBS откроется панель с QR-кодом. Сервер продолжает работать после закрытия OBS. Для остановки нажми **Остановить сервер** в настройках панели на ПК.

### Twitch и DonationAlerts

В разделе **Сервисы** на ПК войди в нужные аккаунты. Для управления сценами, микшером и клипами вход не нужен. Перед изменением названия проверь имя канала в **Настройках эфира**. Площадка для самой трансляции задаётся в OBS.

## Если что-то пошло не так

| Проблема | Что проверить |
| --- | --- |
| Телефон не видит ПК | Проверь общую сеть, гостевой Wi-Fi, VPN и доступ Pocket OBS через брандмауэр для частной сети. После смены сети перезапусти сервер. |
| QR не читается | Введи 16 символов с ПК или вставь ссылку из QR. Можно выбрать снимок через **QR из фото**. Распознавание выполняется в браузере телефона. |
| Нет связи с OBS | Проверь WebSocket, порт и пароль. Для портативной установки выбери ручное подключение. |
| Нет вибрации | Внизу панели проверь **Отклик кнопок**. Поддержка зависит от устройства, браузера и системных настроек. |
| Установщик сообщает о занятом порте | В старой панели на ПК нажми **Остановить сервер**. Закрытие вкладки оставляет его запущенным. |

## Обновление и удаление

Для обновления закрой OBS, останови сервер и запусти новый установщик. Настройки сохранятся. Обнови страницу на телефоне.

Для удаления отключи скрипт в OBS, останови сервер и удали папку установки из меню «Пуск». Настройки и история хранятся отдельно в `%APPDATA%\PocketOBS`. Удаляй эту папку, только если хочешь сбросить данные.

## Разработка

[Сборка и тестирование](docs/BUILD.md) · [История версий](CHANGELOG.md) · [Лицензии сторонних компонентов](LICENSES.txt)

При сообщении об ошибке укажи версию Pocket OBS, ОС телефона, браузер и шаги для повторения. Скрой QR-код, ссылки подключения, пароли, данные чата и донаты на скриншотах.

Pocket OBS — независимый проект. OBS Studio, Twitch, Discord и DonationAlerts принадлежат соответствующим правообладателям.
