![Vector · Business process automation](docs/media/cover.png)

[![Release v0.11.0](https://img.shields.io/badge/Release-v0.11.0-006a86)](https://github.com/IvanZhutyaev/vector/releases/tag/v0.11.0)
[![Vector CI](https://github.com/IvanZhutyaev/vector/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/IvanZhutyaev/vector/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.27-006a86)
![Vue](https://img.shields.io/badge/Vue-3-18765b)
![TypeScript](https://img.shields.io/badge/TypeScript-6-235db3)
![FastAPI](https://img.shields.io/badge/Python-FastAPI-087b73)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-36588d)

**[Try the live demo](https://ivanzhutyaev.github.io/vector/) · [Русская версия](README.ru.md) · [32-second tour](https://github.com/IvanZhutyaev/vector/releases/download/v0.11.0/tour.mp4) · [Download the offline demo](https://github.com/IvanZhutyaev/vector/releases/download/v0.11.0/Vector-offline.zip) · [API](contracts/openapi.yaml)**

[For inspection only](LICENSE) · Reuse in other projects requires separate written permission from the rights holders.

Which process should a company automate first? Vector helps a manager trace a proposal back to company documents, estimate its return and decide whether a pilot meets the agreed quality target.

[![Business map for Sever, a fictional retailer. Inventory checks account for 100 of the 180 hours the team could save each month.](docs/media/map.png)](https://ivanzhutyaev.github.io/vector/)

## Try a decision in one minute

Open the [interactive map](https://ivanzhutyaev.github.io/vector/) without signing in. The interface is in Russian. The [short video](https://github.com/IvanZhutyaev/vector/releases/download/v0.11.0/tour.mp4) has English captions. For offline use, unzip the [archive](https://github.com/IvanZhutyaev/vector/releases/download/v0.11.0/Vector-offline.zip) and open **Vector.html** in Chrome or Edge.

1. Choose **Склад → Схема**. The warehouse checks 1,200 items a month. Cutting each check from eight minutes to three would free up **100 hours**.
2. Select **Изменить этап**, change the target for the second step from one minute to two, then select **Сохранить**. The forecast drops to **80 hours**.
3. Select **Сбросить параметры → Пилот → Смоделировать пилот**. Enter three minutes and five errors per 100 items. The pilot fails even though it meets the time target. Change five errors to two and it passes both checks.

In the [portfolio example](https://ivanzhutyaev.github.io/vector/#/demo/finance), reduce the budget from 250,000 to 180,000 RUB and choose **Подобрать портфель**. Select **Сбросить демо** to return to the original map.

Both demos use fictional data and run calculations in your browser. Document retrieval, language models, user accounts and persistent plans require the full application.

## From evidence to a pilot

| Check the evidence | Set a budget |
| --- | --- |
| [![Conflicting return policies with citations](docs/media/sources.png)](docs/media/sources.png) | [![Portfolio selection and discounted cash flows](docs/media/finance.png)](docs/media/finance.png) |
| The handbook says 24 hours. The policy says 48. Search shows both passages so the process owner can resolve the conflict. | With a ₽250,000 cap, the example portfolio includes inventory checks and invoice entry. Compare forecast cash flows with actual costs. |
| **Model a change** | **Review the outcome** |
| [![Current and proposed warehouse process](docs/media/sever-process.png)](docs/media/sever-process.png) | [![Pilot quality and time checks](docs/media/passed.png)](docs/media/passed.png) |
| Inspect each step and adjust the assumptions behind the estimate. | Compare the sample with the agreed limits before rolling out the change. |

## Run the full application

Use a fresh clone and Docker Compose 2.24.4 or newer. The development stack uses demo AI responses by default without an `.env` file. No model key is required.

```bash
git clone https://github.com/IvanZhutyaev/vector.git
cd vector
docker compose -p vector-dev -f infrastructure/docker-compose.yml up --build
```

Open [the demo](http://localhost:5173/demo) or [the workspace](http://localhost:5173). Check [API readiness](http://localhost:8080/readyz). The stack publishes ports 5173, 8080, 8000 and 5432. Use an isolated development machine with sample data. Stop it with `docker compose -p vector-dev -f infrastructure/docker-compose.yml down`.

## Engineering guide

| Area | Where to start |
| --- | --- |
| [Vue 3, Pinia and TypeScript](frontend/src/) | [Financial scenarios](frontend/src/services/finance.ts), browser OCR, process maps and reports |
| [Go API](backend/cmd/api/main.go) | [Matching and scoring](backend/internal/service/matching.go), role checks, sessions and transactional pilot decisions |
| [Python and FastAPI](ai/app/) | [Document retrieval](ai/app/core/knowledge.py), source comparison and [provider selection](ai/app/core/runtime.py) |
| [PostgreSQL](backend/internal/migrate/migrations/) | Versioned process models, company records, financial plans and audit history |
| [Delivery](.github/workflows/ci.yml) | Frontend tests, Go and Python checks, database migrations and end-to-end scenarios |

The server supports GigaChat and local Qwen models for development. The browser demo uses neither. Payments and escrow are simulated. The example savings are forecasts for a fictional retailer.

[Architecture](docs/architecture.md) · [Development and testing](docs/guide.md) · [Quality checks](docs/quality.md) · [Changelog](CHANGELOG.md) · [Deployment](DEPLOY.md) · [Build the demo](docs/demo.md)

[API walkthrough](docs/workshop.md) · [Data model](docs/database.md) · [AI and data flow](docs/ai.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

## Team

[Ivan Zhutyaev](https://github.com/IvanZhutyaev) led backend development, API contracts and infrastructure. Sergey led frontend development and Amir led AI Core. The team integrated the full workflow and presented the project at a hackathon.

[Engineering case study · Two approvals, one settlement](docs/pilot-acceptance.md) · [Team contributions (RU)](docs/portfolio.md) · [Presentation and demo materials](https://github.com/IvanZhutyaev/vector/releases/tag/v0.11.0)
