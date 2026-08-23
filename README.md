# Datong Specialty Industry Coordination

山西大同土特产富民产业协同服务，覆盖产区计划、加工点容量、产业物资申请、批次调运签收、质量事件和审计。系统面向合作社协调员、产地调度员和质量审计员，帮助黄花、杂粮、药材等产区把生产、加工、质量处置和履约配送串成可恢复的业务流程。

## Run

`GOTOOLCHAIN=local go run ./cmd/server`

The service exposes `/healthz`, `/readyz`, `/v1/login`, `/v1/plans`, `/v1/requests`, `/v1/dispatches` and `/v1/incidents`.

The SQLite database is created and migrated on startup. A coordinator can activate a production plan and approve resource requests; a dispatcher advances batch deliveries; an auditor reads immutable quality and allocation audit events. Sessions are revocable and expire server-side; role checks distinguish coordinator, dispatcher and auditor workflows.

## Verify

`go test ./... -count=1`

`go test -race ./... -count=1`

`go vet ./...`

`go build ./...`
