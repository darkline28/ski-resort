# Проверки backend

Из каталога `backend` выполните `go test ./...` и `go vet ./...`. При наличии поддержки детектора гонок выполните `go test -race ./...`.

Для интеграционных тестов создайте базу `ski_final_test` в отдельном экземпляре PostgreSQL. Роль подключения должна иметь право создавать схемы и расширение `btree_gist`. В каждой проверке создаётся отдельная схема с миграциями структуры и собственными данными. После проверки эта схема удаляется. Без переменной подключения тесты явно пропускаются.

```bash
export SKI_TEST_DATABASE_URL='postgres://test:test@127.0.0.1:55432/ski_final_test?sslmode=disable'
go test -v -count=1 ./cmd/app
go test -race -count=1 ./...
go test -coverpkg=./internal/... -coverprofile=/tmp/ski-backend.cover \
  ./cmd/app ./internal/admin ./internal/auth ./internal/instructors ./internal/middleware ./internal/rental
go tool cover -func=/tmp/ski-backend.cover
```

Демонстрационные миграции проверяются отдельно от тестовой схемы.
