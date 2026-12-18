[![Vector · Business process automation](docs/media/cover.png)](https://ivanzhutyaev.github.io/vector/)

**[Try the demo](https://ivanzhutyaev.github.io/vector/)** · [32-second tour](https://github.com/IvanZhutyaev/vector/releases/download/v1.0.0/tour.mp4) · [Documentation (RU)](docs/README.md) · [Русская версия](README.ru.md)

**Vector helps teams decide which process to automate first.** Trace a bottleneck back to a company document, compare projects within a budget and check whether a pilot met its targets.

## Try a pilot in one minute

At Sever, a fictional retailer, staff check 1,200 inventory items a month. Cutting each check from eight minutes to three could free up **100 hours a month**. Would you accept the change if errors increased?

[![Sever’s process map. The warehouse accounts for 100 of the 180 hours the team could save each month.](docs/media/map.png)](https://ivanzhutyaev.github.io/vector/)

1. [Open the pilot](https://ivanzhutyaev.github.io/vector/#/demo#pilot) and select **Смоделировать пилот** (simulate pilot).
2. Enter **3 minutes** and **5 errors per 100 checks**. The pilot needs work. The limit is three errors.
3. Change the error count to **2**. Both targets now pass.

The [web demo](https://ivanzhutyaev.github.io/vector/) and [offline ZIP](https://github.com/IvanZhutyaev/vector/releases/download/v1.0.0/Vector-offline.zip) run in Russian with sample data, no sign-in and no AI service. The full application adds document search with citations, an AI copilot and saved plans. Payments are simulated.

## Backend engineering

[Ivan Zhutyaev](https://github.com/IvanZhutyaev) led development of the [Go API](backend/cmd/api/main.go), the OpenAPI contract and deployment infrastructure. He also integrated the [Python AI service](backend/internal/aiclient/client.go).

If a customer approves the same pilot in two tabs, [PostgreSQL row locks](docs/pilot-acceptance.md) let one approval commit. The other request returns HTTP 409. The [integration test](backend/internal/repository/pilot_transaction_test.go) checks that the simulated payout happens once and that a failed settlement rolls back the approval.

[Retrieval tests](docs/quality.md#проверка-цитат) cover 100 synthetic questions across five industries. The Go API checks each answer against the cited passage. [Vector CI](https://github.com/IvanZhutyaev/vector/actions/workflows/ci.yml) also tests session revocation and dependency failures.

## Run locally

Use Docker Compose 2.24.4+ on an isolated development machine. A fresh clone uses simulated AI responses without a provider key.

```bash
git clone https://github.com/IvanZhutyaev/vector.git
cd vector
docker compose -p vector-dev -f infrastructure/docker-compose.yml up --build
```

Open the [workspace](http://localhost:5173) or check [API readiness](http://localhost:8080/readyz). See [setup and shutdown](docs/guide.md) for ports, model settings and cleanup.

[Architecture](docs/architecture.md) · [OpenAPI](contracts/openapi.yaml) · [v1.0.0](https://github.com/IvanZhutyaev/vector/releases/tag/v1.0.0) · [Team](docs/team.md)

[For inspection only](LICENSE). Reuse in other projects requires separate written permission from the rights holders.
