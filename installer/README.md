# Jurassic Industrialization

Оригинальный Jurassic World Rebirth 3.1.7 + 12 технических/приключенческих модов. Minecraft 1.20.1, Forge 47.4.32, Java 17.

## Windows
Запустите `Jurassic-Industrialization-Setup.exe` обычным пользователем (не от администратора). Выберите 1 — SKLauncher либо 2 — Legacy Launcher, укажите **новый несуществующий каталог**, подтвердите вводом `yes`. Установщик скачает исходный mrpack и указанные в официальном индексе файлы, затем 12 дополнений. После успеха он покажет инструкции для выбранного лаунчера. Forge/Minecraft устанавливает сам лаунчер, вход осуществляется обычным способом с вашей лицензией. Никаких изменений существующих настроек, профилей и миров.

SKLauncher: Installations Manager → New installation → имя Jurassic Industrialization → Version: Forge → 1.20.1 → 47.4.32 → Game directory: новый каталог → Save. [Официальная инструкция](https://docs.skmedix.pl/modding/mod-loaders/forge).

Legacy Launcher: используйте отдельную официальную portable-копию из [llaun.ch](https://llaun.ch/), не меняйте уже установленный экземпляр. После установки консоль и файл `Jurassic-Industrialization-README.txt` покажут точное содержание нового `tl.args` с адресом отдельной папки игры и файла настроек. Установите/выберите Forge 1.20.1-47.4.32 из списка (или [официальный Forge](https://files.minecraftforge.net/)); не включайте подпапки по версиям в этой отдельной копии. [Portable-клиент](https://docs.llaun.ch/en/launcher/portable), [аргументы](https://docs.llaun.ch/en/launcher/arguments).

## Linux
```bash
chmod +x Jurassic-Industrialization-Setup-linux-amd64
./Jurassic-Industrialization-Setup-linux-amd64
```

CLI (необязательно), например:
```powershell
.\Jurassic-Industrialization-Setup.exe --launcher sk --dest "C:\Games\Jurassic Industrialization"
```
`--cache <folder>`: отдельный кеш загрузок;
`--manual-dir <folder>`: официально скачанные вручную файлы (по умолчанию подпапка manual в кеше);
`--base-client <file>`: официальный исходный mrpack, проверяемый в точности по lock.
При блокировке автоматической загрузки CurseForge/Modrinth установщик показывает точную официальную страницу и требуемый путь. Скачайте указанный файл самостоятельно, поместите в manual и повторите ту же команду. Зеркал нет. Кеш прошедших проверку файлов используется повторно; ошибочные файлы не перезаписываются. Если ошибка при распаковке, новый неполный каталог не удаляется автоматически; проверьте его и выберите новый каталог для следующей попытки.

Установщик включает только собственный код и метаданные/ссылки. Он не включает JAR модов, игру, лаунчер или обход авторизации. Проверки размера, SHA-1/SHA-512 (и SHA-256, где есть), HTTPS, исключение перезаписи, имена ZIP без обхода директорий/ссылок, 112 JAR в итоговом клиенте.

## Исходники
Go 1.25, стандартная библиотека без сторонних пакетов:
```bash
go test .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o Jurassic-Industrialization-Setup.exe .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o Jurassic-Industrialization-Setup-linux-amd64 .
```
Тест Original использует официальный base.mrpack в ../../original/base.mrpack или путь из переменной окружения JWR_BASE_CLIENT; если архив отсутствует, этот интеграционный тест пропускается. Остальные тесты работают без сторонних архивов.
