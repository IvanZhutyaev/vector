# Демо «Севера»

[Открыть в браузере](https://ivanzhutyaev.github.io/vector/) · [Скачать ZIP версии 0.11.0](https://github.com/IvanZhutyaev/vector/releases/download/v0.11.0/Vector-offline.zip) · [Пройти сценарий за минуту](../README.ru.md#попробовать-за-минуту) · [Видео и слайды](https://github.com/IvanZhutyaev/vector/releases/tag/v0.11.0)

Распакуйте ZIP и откройте **Vector.html** в Chrome или Edge. Веб-страница и автономный файл используют вымышленные данные. Изменения хранятся в памяти вкладки до сброса или перезагрузки. Для поиска по своим документам и работы с языковой моделью нужен [сервер](guide.md#запуск-всего-сразу).

## Локальная проверка

[Сборщик](../scripts/build-pitch.py) встраивает интерфейс Vue, каталог сценариев, шрифты и лицензии в один HTML. Политика `connect-src 'none'` блокирует сетевые запросы приложения. Выполните команды из корня проекта в Bash с Node.js 24 и Python 3.13.

```bash
python3 -m venv .venv
source .venv/bin/activate
python -m pip install -r ai/requirements.txt playwright==1.62.0
python -m playwright install --only-shell chromium
npm ci --prefix frontend
python scripts/build-pitch.py --pages
python scripts/build-pitch.py
unzip -p frontend/dist/Vector-offline.zip Vector.html | cmp - frontend/dist/pages/index.html
python scripts/check-pages.py
python scripts/rehearse-pitch.py
```

[Browser demo](../.github/workflows/demo.yml) сверяет обе сборки и проверяет карту, расчёт, пилот, бюджет и сброс в Chromium. Для сайта проверяются также мобильный экран и прямые ссылки, для ZIP — работа без сети и экспорт файлов. Результаты сборки остаются в `frontend/dist/`. Обычная сборка приложения может очистить этот каталог.

Чтобы записать трёхминутный ролик с [титрами](../scripts/pitch.ru.srt), выполните команды ниже. Для монтажа нужны FFmpeg с libx264 и libass и шрифт DejaVu Sans.

```bash
python scripts/rehearse-pitch.py --minutes 3 --record frontend/dist/demo.webm
bash scripts/encode-pitch.sh frontend/dist/demo.webm
```

## Публикация

После успешной проверки изменений в `main` из чистой актуальной копии этой ветки выполните `bash scripts/publish-pages.sh --publish`. [Скрипт](../scripts/publish-pages.sh) собирает и проверяет страницу, затем отправляет изменившийся HTML в корень ветки [gh-pages](https://github.com/IvanZhutyaev/vector/tree/gh-pages). Дождитесь публикации в [Actions](https://github.com/IvanZhutyaev/vector/actions) и проверьте результат.

```bash
curl -fsS https://ivanzhutyaev.github.io/vector/ | cmp - frontend/dist/pages/index.html
python scripts/check-pages.py --url https://ivanzhutyaev.github.io/vector/
```

## Выпуск

Для нового выпуска создайте черновик с тегом `v<версия OpenAPI>`. Загрузите в него изменённые видео и слайды под прежними именами. Остальные записи и слайды [Release assets](../.github/workflows/release-assets.yml) берёт из v0.11.0. В каталоге с семью файлами выпуска, включая свежую сборку ZIP, выполните команду ниже.

```bash
sha256sum LICENSE Vector-offline.zip Vector.mp4 Vector.pdf Vector.pptx openapi.yaml tour.mp4 > SHA256SUMS
```

Добавьте в Git только [манифест](../releases/) по пути `releases/<тег>/SHA256SUMS` и обновите [историю версий](../CHANGELOG.md). После отправки в `main` GitHub Actions заново собирает ZIP из исходников, сверяет контрольные суммы и добавляет недостающие файлы в черновик. Публикуйте выпуск для проверенного коммита после успешного CI. После публикации отдельная задача проверит загрузки без авторизации.
