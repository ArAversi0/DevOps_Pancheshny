# Лабораторная работа № 6: Go kit, вариант 4

Модуль `example.com/devops_6` содержит базовый пример заказов и сервис платежей. Оба используют сервис, endpoint и HTTP-транспорт Go kit; платежи также доступны через gRPC-транспорт Go kit. Хранилище в памяти процесса, при перезапуске данные теряются.

## Сборка и запуск

Нужен Go 1.21 или 1.22. В каталоге `devops_6`:

```sh
go mod download
go test ./...
go run ./cmd/server
```

HTTP слушает 8080, gRPC 9090. Обе службы используют один экземпляр хранилища платежей. Создайте заказ и сохраните его ID:

```sh
curl -s -X POST localhost:8080/orders -H 'Content-Type: application/json' -d '{"customer_id":"cust-1","restaurant_id":"rest-42","order_items":[{"product_code":"P001","name":"Pizza","unit_price":550,"quantity":1}]}'
curl localhost:8080/orders/ID
curl -X PATCH localhost:8080/orders/ID/status -H 'Content-Type: application/json' -d '{"status":"Completed"}'
```

Аналогично платежи:

```sh
curl -s -X POST localhost:8080/payments -H 'Content-Type: application/json' -d '{"amount":125.5,"currency":"RUB","sender_id":"user-1"}'
curl localhost:8080/payments/ID
curl -X PATCH localhost:8080/payments/ID/status -H 'Content-Type: application/json' -d '{"status":"Completed"}'
grpcurl -plaintext -d '{"id":"ID"}' localhost:9090 payment.v1.PaymentService/GetByID
grpcurl -plaintext -d '{"id":"ID","status":"Paid"}' localhost:9090 payment.v1.PaymentService/ChangeStatus
grpcurl -plaintext -d '{"amount":42,"currency":"RUB","senderId":"user-2"}' localhost:9090 payment.v1.PaymentService/Create
```

Подставьте фактический UUID вместо ID. В PowerShell используйте `curl.exe` и корректное экранирование JSON, либо выполняйте примеры в Bash. При неизвестном ID возвращается HTTP 404 или gRPC NotFound; неверные обязательные поля дают HTTP 400 или gRPC InvalidArgument. Денежное значение float64 следует условию задания; для реальных платежей применяют целые минимальные единицы или десятичную арифметику.

## Docker

```sh
docker build -t devops6:local .
docker run --rm -p 8080:8080 -p 9090:9090 devops6:local
```

Dockerfile использует Go 1.21 для сборки и Alpine для запуска. Сгенерированные файлы `.pb.go` включены в проект; protoc для обычной сборки не нужен. При изменении proto установить protoc 25.3, protoc-gen-go v1.33.0 и protoc-gen-go-grpc v1.3.0, затем выполнить:

```sh
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative api/payment.proto
```

Структура: `api/` — proto и генерируемый код, `internal/domain/` — сущности, сервисы и in-memory репозитории, `internal/transport/` — endpoint и транспорты, `cmd/server/` — точка входа. Для CI рабочий каталог — `devops_6`, команды `go mod download`, `go test ./...`, `go build ./cmd/server`, матрица версий Go 1.21/1.22.
