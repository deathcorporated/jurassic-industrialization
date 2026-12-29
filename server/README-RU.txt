JURASSIC INDUSTRIALIZATION · 3.1.7-r1
Minecraft Java Edition 1.20.1 • Forge 47.4.32 • Java 17

Новая частная модификация Jurassic World Rebirth — Dinosaurs & Tech 3.1.7 (автор оригинала: kesselot).
Для троих: динопарк, промышленность, данжи и боссы. На клиенте 112 JAR, на сервере 93 JAR.
Новые: Applied Energistics 2 + GuideME, Industrial Foregoing + Titanium, L_Ender's Cataclysm + Lionfish API + Curios, YUNG's Better Dungeons, The Twilight Forest, FTB Chunks + FTB Teams + FTB Library. Исходные YUNG's API и Architectury уже присутствуют. Точные версии, URL и хеши — в jurassic-industrialization.lock.json.

КЛИЕНТ (SKlauncher)
1. Импортируйте Jurassic-Industrialization-3.1.7.mrpack через Installations Manager → Import modpack (или импорт локальных файлов в вашей версии SKlauncher).
2. Создайте ОТДЕЛЬНЫЙ профиль/папку. Forge 47.4.32, Minecraft 1.20.1, Java 17. Не смешивайте с другими сборками.
3. Если лаунчер не принимает официальные ссылки CurseForge на 4 дополнения, используйте локальный конструктор ниже. Он сам получает их из официального источника и помещает в локальный .mrpack, который не нужно публиковать или пересылать.

КОНСТРУКТОР ДЛЯ LINUX/WINDOWS (Python 3.9+, без дополнительных пакетов)
Распакуйте данный ZIP в новую папку. Все файлы сохраняются внутри этой папки по умолчанию. Указанная папка результата должна быть новой; исходные ZIP и чужие миры не редактируются.
Linux: python3 install_jurassic.py both
Windows: py -3 install_jurassic.py both
Только сервер: python3 install_jurassic.py server
Только клиент с локальными CF файлами: python3 install_jurassic.py client --embed-cf --out ./client-local
Из уже скачанного официального server ZIP: python3 install_jurassic.py server --base-server /путь/к/JurassicWorldRebirth-Server-3.1.7.zip
Если загрузка заблокирована, открывайте указанную официальную страницу, сохраняйте файл с точным именем в downloads либо укажите --manual-dir <папка>. Скрипт проверяет размер и хеши; не использует зеркала, не обходит ограничения. При сбое можно повторять с тем же download cache и новой пустой папкой --out.

СЕРВЕР
1. Конструктор скачивает/проверяет официальный server pack 3.1.7 и все 12 дополнений. Выход: Jurassic-Industrialization/server с оригинальными конфигурациями и стартовыми скриптами.
2. На хосте установить Java 17 или использовать Java-инструкции оригинального HOW-TO-RUN.md.
3. Запуск Linux: cd Jurassic-Industrialization/server && bash start.sh ; Windows: start.bat.
4. Ознакомьтесь с EULA Minecraft и самостоятельно примите её, если согласны. Установщик не делает этого за вас и не запускает сервер автоматически.
5. В variables.txt по умолчанию оригинальный лимит 4G; для троих и крупных заводов разумно начать с 6–8G при наличии свободной RAM (не отдавайте игре всю память ПК). Не включайте форслоад всех чанков. Откройте сервер друзьям только после настройки whitelist.
6. Для всех участников одинаковая версия сборки. Не ставьте клиентские графические моды на сервер. Не переносите старые миры до отдельной резервной копии и проверки в новом мире.

Права: оригинальный модпак и моды скачиваются из официальных источников. Эта ZIP-сборка инструмента содержит только наш скрипт, хеши и ссылки; не содержит копии FTB/Twilight Forest JAR или исходного server ZIP. FTB разрешает распространение своих модов через CurseForge: https://feed-the-beast.com/raw/docs/mod-license. Не публикуйте приватные архивы со встроенными чужими JAR.

Оригиналы: https://modrinth.com/modpack/jurassic-world-rebirth/version/3.1.7 и https://www.curseforge.com/minecraft/modpacks/jurassic-world-rebirth/files/10628099.
