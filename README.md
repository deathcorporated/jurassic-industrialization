# Jurassic Industrialization

Частная сборка для троих на базе **Jurassic World Rebirth — Dinosaurs & Tech 3.1.7** автора kesselot.

**Minecraft Java 1.20.1 • Forge 47.4.32 • Java 17**

- Парк: Fossils & Archeology: Revival, естественный спавн динозавров, декор, лаборатории и вольеры.
- Промышленность: Mekanism + Thermal (оригинал), AE2 + Industrial Foregoing (добавлены), постоянная добыча руд, фермы и сеть автокрафта.
- Приключения: Cataclysm, YUNG's Better Dungeons, Twilight Forest.
- Команда: FTB Chunks, FTB Teams и FTB Library.

Версии закреплены в `server/jurassic-industrialization.lock.json` и в `installer/lock.json`. Все 12 новых JAR одинаковые на клиенте и сервере. Клиент 112 JAR, сервер 93 JAR. Исходный сервер Forge 47.4.32, исходный `.mrpack` указывал 47.4.29; новый клиент синхронизирован с сервером.

## Установить клиент

Windows: скачать `Jurassic-Industrialization-Setup.exe`, запустить обычным пользователем, выбрать SKLauncher или Legacy Launcher, указать **новую** папку. После установки консоль показывает настройку профиля и выбор точного Forge в лаунчере. Для Linux доступен отдельный CLI установщик из того же исходного кода. Игра и лаунчер не включены, используйте обычную авторизацию. Старые профили, настройки и миры не редактируются.

Клиент также можно собрать в `.mrpack` локально из официального оригинала командой:

```bash
cd server
python3 install_jurassic.py client
# Если лаунчер ограничивает официальные CurseForge URL:
python3 install_jurassic.py client --embed-cf --out ./client-local
```

## Установить сервер

```bash
cd server
python3 install_jurassic.py server
cd Jurassic-Industrialization/server
bash start.sh
```

Windows: `py -3 install_jurassic.py server`, затем `start.bat` в новой папке сервера. Для уже загруженного server ZIP можно передать `--base-server PATH`. Оригинальные настройки и стартовые скрипты сохраняются. Установщик не принимает EULA, не запускает сервер и не открывает сетевой порт. Пользователь сам должен согласиться с Minecraft EULA. Настройте whitelist и память с учётом доступной RAM.

## Собрать установщики из исходников

Go 1.25.5, стандартная библиотека; сторонние Go-пакеты не нужны.

```bash
cd installer
go test .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o Jurassic-Industrialization-Setup.exe .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o Jurassic-Industrialization-Setup-linux-amd64 .
```

Подробные инструкции: `server/README-RU.txt`, `installer/README.md`.

## Источники и лицензии

Исходный модпак: [клиент на Modrinth](https://modrinth.com/modpack/jurassic-world-rebirth/version/3.1.7), [официальный серверный архив](https://www.curseforge.com/minecraft/modpacks/jurassic-world-rebirth/files/10628099). Все оригинальные моды и дополнения принадлежат их авторам. Этот репозиторий предназначен для исходного кода и воспроизводимой конфигурации сборщика: **он не содержит чужих JAR, Minecraft, оригинального архива или исходного модпака**. Файлы получают с официальных страниц авторов/CurseForge/Modrinth. Проверяются размер и хеши. Доступ через неавторизованные зеркала не предусмотрен. [Лицензия FTB](https://feed-the-beast.com/raw/docs/mod-license): не распространяйте FTB бинарники вне разрешённых каналов. Не публикуйте приватные `.mrpack` с встроенными чужими JAR и серверные архивы сторонних авторов.

См. `server/VERIFICATION.txt` для проверок файлов и ограничений тестов. Windows EXE собран из исходника, но фактическое выполнение на Windows должно проверяться отдельно.
