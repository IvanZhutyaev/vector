# Сборка демо и выпуск «Вектора»

[Документация](README.md) · [Сценарии демо](demo.md) · [Публикация на GitHub Pages](#публикация) · [Выпуск](#выпуск)

## Локальная проверка

[Сборщик](../scripts/demo/build.py) встраивает интерфейс Vue, каталог сценариев, шрифты и лицензии в один HTML. Политика `connect-src 'none'` блокирует сетевые запросы приложения. Выполните команды из корня проекта в Bash с Node.js 24 и Python 3.13.

```bash
python3 -m venv .venv
source .venv/bin/activate
python -m pip install -r ai/requirements.txt playwright==1.62.0
python -m playwright install --only-shell chromium
npm ci --prefix frontend
python scripts/demo/build.py --pages
python scripts/demo/build.py
unzip -p frontend/dist/Vector-offline.zip Vector.html | cmp - frontend/dist/pages/index.html
python scripts/demo/check-pages.py
python scripts/demo/check-offline.py
```

[Browser demo](../.github/workflows/demo.yml) сверяет обе сборки и проверяет карту, расчёт, пилот, бюджет и сброс в Chromium. Для сайта проверяются также мобильный экран и прямые ссылки, для ZIP — работа без сети и экспорт файлов. Результаты сборки остаются в `frontend/dist/`. Обычная сборка приложения может очистить этот каталог.

Чтобы записать трёхминутный ролик с [титрами](../scripts/demo/captions.ru.srt), выполните команды ниже. Для монтажа нужны FFmpeg с libx264 и libass и шрифт DejaVu Sans.

```bash
python scripts/demo/check-offline.py --minutes 3 --record frontend/dist/demo.webm
bash scripts/demo/encode-video.sh frontend/dist/demo.webm
```

## Публикация

После успешной проверки изменений в `main` из чистой актуальной копии этой ветки выполните `bash scripts/demo/publish-pages.sh --publish`. [Скрипт](../scripts/demo/publish-pages.sh) собирает и проверяет страницу, затем отправляет изменившийся HTML в корень ветки [gh-pages](https://github.com/IvanZhutyaev/vector/tree/gh-pages). Дождитесь публикации в [Actions](https://github.com/IvanZhutyaev/vector/actions) и проверьте результат.

```bash
curl -fsS https://ivanzhutyaev.github.io/vector/ | cmp - frontend/dist/pages/index.html
python scripts/demo/check-pages.py --url https://ivanzhutyaev.github.io/vector/
```

## Выпуск

Версию продукта задаёт `info.version` в [OpenAPI](../contracts/openapi.yaml). До создания тега обновите `__version__` в [AI Core](../ai/app/__init__.py) и выполните в каталоге `frontend/` команду `npm version <версия> --no-git-tag-version`. Проверьте изменения в `package.json` и `package-lock.json`. Из корня запустите [проверку версий и контрактов](../scripts/ci/check-docs.py) по [инструкции](../CONTRIBUTING.md#проверки-перед-отправкой).

Для нового выпуска создайте черновик с тегом `v<версия OpenAPI>`. Загрузите в него изменённые видео и слайды под прежними именами. Остальные записи и слайды [Release assets](../.github/workflows/release-assets.yml) берёт из v0.11.0. В каталоге с семью файлами выпуска, включая свежую сборку ZIP, выполните команду ниже.

```bash
sha256sum LICENSE Vector-offline.zip Vector.mp4 Vector.pdf Vector.pptx openapi.yaml tour.mp4 > SHA256SUMS
```

Из каталога с файлами выпуска добавьте в Git только [манифест](../releases/) по пути `releases/<тег>/SHA256SUMS` и обновите [историю версий](../CHANGELOG.md). После отправки в `main` GitHub Actions заново собирает ZIP из исходников, сверяет контрольные суммы и добавляет недостающие файлы в черновик. Публикуйте выпуск для проверенного коммита после успешного CI. После публикации отдельная задача проверит загрузки без авторизации.
