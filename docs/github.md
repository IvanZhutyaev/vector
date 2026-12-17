# Оформление карточки GitHub

[План портфолио](../PORTFOLIO_ROADMAP.md) · [Репозиторий](https://github.com/IvanZhutyaev/vector) · [Настройки](https://github.com/IvanZhutyaev/vector/settings)

## About

На [странице проекта](https://github.com/IvanZhutyaev/vector) нажмите шестерёнку рядом с **About**, заполните поля и нажмите **Save changes**. Если доступен флажок **Use your GitHub Pages website**, он подставит адрес демо автоматически.

**Description**

```text
AI-powered platform for business process automation. Analyze company documents, estimate ROI and track pilot results with Go, Vue and Python.
```

**Website**

```text
https://ivanzhutyaev.github.io/vector/
```

**Topics**

Добавьте 13 тем. Если после вставки они не разделились, вводите по одной и нажимайте Enter. Перед сохранением проверьте, что каждая тема отображается отдельной меткой.

```text
golang vue3 typescript python fastapi postgresql rag llm docker-compose business-process-automation decision-support gigachat artificial-intelligence
```

Вместо формы можно использовать GitHub CLI от имени администратора репозитория. Команда сохраняет существующие темы и добавляет недостающие. Прав на запись файлов недостаточно для изменения этих настроек.

```bash
gh repo edit IvanZhutyaev/vector \
  --description "AI-powered platform for business process automation. Analyze company documents, estimate ROI and track pilot results with Go, Vue and Python." \
  --homepage "https://ivanzhutyaev.github.io/vector/" \
  --add-topic golang,vue3,typescript,python,fastapi,postgresql,rag,llm,docker-compose,business-process-automation,decision-support,gigachat,artificial-intelligence
```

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

[Скачайте обложку в PNG](https://raw.githubusercontent.com/IvanZhutyaev/vector/main/docs/media/social-preview.png) размером 1280 × 640. В [настройках репозитория](https://github.com/IvanZhutyaev/vector/settings) откройте **General → Social preview → Edit → Upload an image** и выберите этот файл. В самом README используется более узкая обложка.

Проверить результат можно без публикации ссылки в соцсетях. GitHub возвращает `true` в поле `usesCustomOpenGraphImage` и адрес загруженной картинки в `openGraphImageUrl`.

```bash
gh api repos/IvanZhutyaev/vector --jq '{description, homepage, topics}'
gh api graphql -f query='query{repository(owner:"IvanZhutyaev",name:"vector"){usesCustomOpenGraphImage openGraphImageUrl}}' --jq '.data.repository'
```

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

### Запись в Selected Projects

В [README профиля](https://github.com/IvanZhutyaev/IvanZhutyaev/blob/main/README.md#selected-projects) «Вектор» расположен между EventFlow и Cluster. Для всех проектов используется один формат — название со ссылкой и короткое описание.

```markdown
### [Vector](https://github.com/IvanZhutyaev/vector)

AI-powered platform that helps teams analyze business processes, estimate
the return on automation and track pilot results.
```
