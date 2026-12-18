[![Вектор · Автоматизация бизнес-процессов](docs/media/cover-ru.png)](https://ivanzhutyaev.github.io/vector/)

**[Открыть демо](https://ivanzhutyaev.github.io/vector/)** · [Видео на 3 минуты](https://github.com/IvanZhutyaev/vector/releases/download/v1.0.0/Vector.mp4) · [Документация](docs/README.md) · [English](README.md)

**«Вектор» помогает выбрать, какой процесс автоматизировать первым.** Найдите узкое место в документах компании, сравните проекты с учётом бюджета и проверьте, достиг ли пилот цели.

## Попробовать за минуту

На складе вымышленной сети «Север» сверяют 1 200 позиций в месяц. Если сократить время сверки с восьми минут до трёх, освободится **100 часов в месяц**. Стоит ли принимать работу, если ошибок стало больше?

[![Карта «Севера». Из 180 часов в месяц на склад приходится 100.](docs/media/map.png)](https://ivanzhutyaev.github.io/vector/)

1. [Откройте пилот](https://ivanzhutyaev.github.io/vector/#/demo#pilot) и нажмите **Смоделировать пилот**.
2. Укажите **3 минуты** и **5 ошибок на 100 операций**. Появится «Нужна доработка». Допустимо не больше трёх ошибок.
3. Замените число ошибок на **2**. Теперь выполнены оба условия и статус меняется на «Цель достигнута».

[Демо в браузере](https://ivanzhutyaev.github.io/vector/) и [автономный ZIP](https://github.com/IvanZhutyaev/vector/releases/download/v1.0.0/Vector-offline.zip) работают на учебных данных без регистрации и серверного ИИ. В полной версии доступны поиск по документам с цитатами, ИИ-копилот и сохранение планов. Платежи имитируются.

## Серверная часть

[Иван Жутяев](https://github.com/IvanZhutyaev) отвечал за [API на Go](backend/cmd/api/main.go), контракт OpenAPI и инфраструктуру развёртывания. Он также реализовал [Go-клиент для связи с AI Core](backend/internal/aiclient/client.go).

Если заказчик принимает один пилот в двух вкладках, [блокировка строки в PostgreSQL](docs/team.md#два-запроса-на-приёмку) позволяет завершить приёмку только один раз. Второй запрос получает HTTP 409. [Интеграционный тест](backend/internal/repository/pilot_transaction_test.go) проверяет, что сумма начисляется один раз, а при сбое расчёта транзакция откатывается.

[Проверка поиска](docs/quality.md#проверка-цитат) охватывает 100 учебных вопросов по пяти отраслям. Go API сверяет цитаты с найденными фрагментами. [Vector CI](https://github.com/IvanZhutyaev/vector/actions/workflows/ci.yml) проверяет отзыв сессий и отказы сервисов.

## Запуск

Нужны Docker Compose 2.24.4 или новее и изолированный компьютер для разработки. В чистой копии ИИ использует демонстрационные ответы, ключ провайдера не нужен.

```bash
git clone https://github.com/IvanZhutyaev/vector.git
cd vector
docker compose -p vector-dev -f infrastructure/docker-compose.yml up --build
```

Откройте [рабочий кабинет](http://localhost:5173) или проверьте [готовность API](http://localhost:8080/readyz). Порты, выбор модели и остановка сервисов описаны в [руководстве по запуску](docs/guide.md).

[Архитектура](docs/architecture.md) · [OpenAPI](contracts/openapi.yaml) · [v1.0.0](https://github.com/IvanZhutyaev/vector/releases/tag/v1.0.0) · [Команда](docs/team.md)

[Код доступен для ознакомления](LICENSE). Для использования в других проектах нужно отдельное письменное разрешение правообладателей.
