# Two approvals, one settlement

[Documentation (RU)](README.md) · [Vector](../README.md) · [Try the pilot](https://ivanzhutyaev.github.io/vector/#/demo#pilot) · [Architecture](architecture.md) · [Вклад команды](team.md)

A customer approves a pilot in one tab and clicks **Accept** in another before the first response arrives. Both tabs show a submitted result. Which request gets to close the task, release the simulated payment and update the contractor’s track record?

**Only one transaction can commit the acceptance.** The other request gets an HTTP 409 conflict. A browser demo lets you try the business rules. The concurrency test runs against PostgreSQL 16.

## What happens at the database

The [decision endpoint](https://github.com/IvanZhutyaev/vector/blob/v1.0.0/contracts/openapi.yaml#L1765-L1798) takes a pilot ID and a decision. The [Go service](https://github.com/IvanZhutyaev/vector/blob/v1.0.0/backend/internal/service/pilot.go#L140-L154) checks the customer role. The [repository](https://github.com/IvanZhutyaev/vector/blob/v1.0.0/backend/internal/repository/pilot_decision.go#L49-L102) checks ownership and state while holding row locks.

| Step | Request A | Request B |
| --- | --- | --- |
| 1 | Locks the task with `SELECT … FOR UPDATE`. It is still `PILOT_ACTIVE`. | Tries to lock the same task and waits. |
| 2 | Locks the pilot. Checks the submission, NDA and agreed performance targets. | Waits for the task lock. |
| 3 | Accepts the pilot, releases the reserve, completes the task and records the events in one transaction. | Waits until A commits. |
| 4 | Commits and releases the locks. | Reads `COMPLETED` and exits with `ErrPilotState` before changing the reserve. |

Either request can acquire the first lock. The [HTTP handler](https://github.com/IvanZhutyaev/vector/blob/v1.0.0/backend/internal/handler/pilot.go#L153-L157) maps the rejected transition to `409 INVALID_PILOT_STATE`. A client that lost the first response should reload the pilot to learn the outcome. The server does not replay the original success response.

## What if settlement fails halfway through?

The pilot row has already changed to `ACCEPTED` when the [settlement query](https://github.com/IvanZhutyaev/vector/blob/v1.0.0/backend/internal/repository/pilot_decision.go#L143-L162) runs. It can update only a reserve in state `HELD`. If it updates zero rows, the function returns an error. The deferred rollback undoes the pilot update and its audit trigger. A valid retry can still succeed.

The [integration test](https://github.com/IvanZhutyaev/vector/blob/v1.0.0/backend/internal/repository/pilot_transaction_test.go#L57-L112) checks the resulting database state directly.

| Input | Expected result |
| --- | --- |
| Contractor tries to accept their own work | Access denied |
| Customer accepts with no reserve | Task remains active, pilot remains submitted, no acceptance or trust event survives |
| Two customer approvals with a simulated ₽1,000 reserve and a 12% fee | One commit, one conflict, one acceptance event, one trust event and one audit entry. The fee is ₽120 and the payout is ₽880. |

[Vector CI](https://github.com/IvanZhutyaev/vector/actions/workflows/ci.yml) runs this test on a disposable database. See the [database setup](quality.md#покрытие-go) and the [separate HTTP error mapping test](../backend/internal/handler/http_test.go).

## Where the guarantee ends

The row locks serialize decisions for one task. The database can roll back all changes because the reserve is simulated in PostgreSQL. A real payment provider would introduce a separate failure boundary. A possible extension would record a payment instruction in the same transaction, send it asynchronously with an idempotency key and reconcile the provider’s response.

**Engineering history.** [Ivan Zhutyaev](https://github.com/IvanZhutyaev) worked on the Go API, OpenAPI contracts and infrastructure. Follow the [initial pilot transaction](https://github.com/IvanZhutyaev/vector/commit/ecdd9fcb0c92d31cb06c63563c30ec5d185f07b25fd10e6dfd17e29bb3a3fa76), [fee calculation](https://github.com/IvanZhutyaev/vector/commit/ae1306dd7db69b4f64e3e928311ba10b906fb96c2444d9ded465fedc3d1380b1) and [regression test](https://github.com/IvanZhutyaev/vector/commit/a128d3f01df2aef9d78b65c09f19892cf9e219b7c9c3dbd41a6bb780836e7ed0). Sergey led frontend development and Amir led AI Core. The team integrated the full workflow and presented it at the hackathon.
