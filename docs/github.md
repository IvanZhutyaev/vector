# Оформление карточки GitHub

[План портфолио](../PORTFOLIO_ROADMAP.md) · [Репозиторий](https://github.com/IvanZhutyaev/vector) · [Настройки](https://github.com/IvanZhutyaev/vector/settings)

## About

> AI platform for business process automation. Analyze company documents, estimate ROI and track pilot results with Go, Vue and Python.

Команда ниже применяет описание и добавляет темы, сохраняя уже заданные. Для неё требуется GitHub CLI с правами на изменение настроек репозитория.

```bash
gh repo edit IvanZhutyaev/vector \
  --description "AI platform for business process automation. Analyze company documents, estimate ROI and track pilot results with Go, Vue and Python." \
  --add-topic golang,vue3,typescript,python,fastapi,postgresql,rag,llm,docker-compose,business-process-automation,decision-support,gigachat
```

Для поля **Website** в редакторе **About** используйте [https://ivanzhutyaev.github.io/vector/](https://ivanzhutyaev.github.io/vector/). Это отдельная настройка репозитория.

## Публикация демо

GitHub Pages обслуживает корень ветки [gh-pages](https://github.com/IvanZhutyaev/vector/tree/gh-pages). В ней только `index.html` и `.nojekyll`. [Сборщик](../scripts/build-pitch.py) упаковывает Vue, учебный каталог, шрифты, графику и уведомления о правах в один файл. Политика `connect-src 'none'` запрещает запросы к API. Внешняя языковая модель и ключи не требуются.

[Карта](https://ivanzhutyaev.github.io/vector/) · [Схема](https://ivanzhutyaev.github.io/vector/#/demo#process) · [Расчёт](https://ivanzhutyaev.github.io/vector/#/demo#estimate) · [Пилот](https://ivanzhutyaev.github.io/vector/#/demo#pilot) · [Финансы](https://ivanzhutyaev.github.io/vector/#/demo/finance)

[Маршрутизатор](../frontend/src/pitch.ts) использует фрагмент URL после первого `#`. При прямом переходе или обновлении браузер запрашивает у GitHub только `/vector/`. Ссылка открывает выбранный раздел с исходными данными. Пользовательские замеры в ссылку не включаются.

### Локальная проверка

Запускайте команды в Bash из корня проекта с Node.js 24 и Python 3.13. Нужен Chromium от Playwright. [Проверка](../scripts/check-pages.py) поднимает временный HTTP-сервер с тем же префиксом пути, проходит сценарий в двух размерах окна и отклоняет посторонние запросы.

```bash
python3 -m venv .venv
source .venv/bin/activate
python3 -m pip install -r ai/requirements.txt playwright==1.62.0
python3 -m playwright install --only-shell chromium
npm ci --prefix frontend
python3 scripts/build-pitch.py --pages
python3 scripts/check-pages.py
```

Сборка с `--pages` пишет `frontend/dist/pages/index.html`. Для обновления [автономного ZIP](../hackathon/Vector-offline.zip) запустите `python3 scripts/build-pitch.py` без флага, проверьте `python3 scripts/rehearse-pitch.py` и включите архив в коммит с изменениями демо.

### Обновление сайта

[Browser demo](../.github/workflows/demo.yml) проверяет новую сборку и архив в CI. Публикация выполняется отдельно, после отправки исходников в `main`. В том же окружении из чистой актуальной ветки `main` выполните следующую команду с правом записи в репозиторий.

```bash
bash scripts/publish-pages.sh --publish
```

[Скрипт](../scripts/publish-pages.sh) собирает и проверяет страницу, затем отправляет новый коммит в `gh-pages`, если содержимое изменилось. Он сохраняет историю, не переключает рабочую ветку и останавливается при неожиданных файлах. Если ветка обновилась параллельно, проверьте изменения перед повторной публикацией.

Дождитесь успешного **pages build and deployment** в [Actions](https://github.com/IvanZhutyaev/vector/actions) и проверьте публичную версию.

```bash
curl -fsS https://ivanzhutyaev.github.io/vector/ | cmp - frontend/dist/pages/index.html
python3 scripts/check-pages.py --url https://ivanzhutyaev.github.io/vector/
```

Если сайт возвращает `404`, проверьте [Settings → Pages](https://github.com/IvanZhutyaev/vector/settings/pages). Источник публикации — **Deploy from a branch**, ветка **gh-pages**, каталог **/ (root)**.

## Social Preview

В настройках репозитория откройте **General → Social preview → Edit → Upload an image**. Загрузите [PNG 1280 × 640](media/social-preview.png). В README используются более узкие обложки с тем же знаком.

![Vector · Business process automation](media/social-preview.png)

## Материалы выпуска

Ролики и слайды [первого выпуска](https://github.com/IvanZhutyaev/vector/releases/tag/v0.11.0) хранятся в GitHub Releases. Чтобы получить их локально, запустите в корне проекта `gh release download v0.11.0 --dir tmp/v0.11.0`. Сверьте файлы со списком из Git.

```bash
(cd tmp/v0.11.0 && sha256sum --check ../../releases/v0.11.0/SHA256SUMS)
```

При подготовке следующего выпуска создайте черновик с тегом `v<версия OpenAPI>`. Обновлённые записи и слайды загрузите в черновик под теми же именами. Для остальных медиаматериалов [Release assets](../.github/workflows/release-assets.yml) возьмёт файлы из v0.11.0. В папке с семью подготовленными файлами выполните `sha256sum LICENSE Vector-offline.zip Vector.mp4 Vector.pdf Vector.pptx openapi.yaml tour.mp4 > SHA256SUMS`. Добавьте результат в `releases/<тег>/SHA256SUMS` вместе с обновлённым CHANGELOG.

После отправки списка в `main` задача проверит каждый файл, дополнит черновик и сверит загруженные копии. Опубликуйте выпуск для проверенного коммита после успешного CI. Отдельная задача проверит загрузки по публичным ссылкам без авторизации.

## Карточка проекта

**[Вектор](https://github.com/IvanZhutyaev/vector) · Go, PostgreSQL, OpenAPI, Docker Compose**

Команда представила и защитила на хакатоне платформу для выбора и проверки проектов автоматизации. Руководитель может сверить прогноз с документами, выбрать задачу по бюджету и оценить пилот по скорости и качеству. В [демо](https://ivanzhutyaev.github.io/vector/) используются учебные данные. [Инженерный разбор](pilot-acceptance.md) показывает, как сервер обрабатывает два запроса на приёмку одного результата.

### Формулировка для резюме Ивана

> Разработал на Go API для управления задачами и приёмки пилотов, описал операции в OpenAPI и настроил запуск сервисов через Docker Compose. Объединил приёмку, расчёт комиссии и запись событий в транзакции PostgreSQL. Проверил на двух одновременных запросах, что только один из них фиксирует результат и моделируемую выплату.

[Вклад команды и коммиты](portfolio.md) · [Тест на PostgreSQL](../backend/internal/repository/pilot_transaction_test.go) · [Профиль Ивана](https://github.com/IvanZhutyaev)

### Блок для README профиля

```markdown
## Featured project · [Vector](https://github.com/IvanZhutyaev/vector)

**Go · PostgreSQL · OpenAPI · Docker Compose**

Our team presented Vector to the judges at a hackathon. It helps managers choose a
process to automate and check whether a pilot meets both speed and quality targets.

I built the Go API, documented it in OpenAPI and set up the services with Docker Compose.

**What if a customer approves the same pilot in two tabs?** I used PostgreSQL row
locks to keep the task status, simulated payout and audit trail consistent. A
[concurrency test](https://github.com/IvanZhutyaev/vector/blob/v0.11.0/backend/internal/repository/pilot_transaction_test.go#L57-L104)
checks that one approval succeeds and the other returns a conflict.

[Try the demo](https://ivanzhutyaev.github.io/vector/) · [Engineering write-up](https://github.com/IvanZhutyaev/vector/blob/main/docs/pilot-acceptance.md) · [Architecture](https://github.com/IvanZhutyaev/vector/blob/main/docs/architecture.md) · [Release](https://github.com/IvanZhutyaev/vector/releases/tag/v0.11.0)
```
