# Những việc đang hoãn

## Lỗi lint có sẵn

`.golangci.yml` đặt `new-from-merge-base: origin/master`, nên các lỗi dưới đây (có từ trước khi thêm lint) không làm `make verify` fail. Sửa xong hết thì bỏ dòng `new-from-merge-base` để lint chặn toàn repo.

Kết quả golangci-lint v2.14.0, linter `standard` + gofmt + goimports:

- `confighelper/config.go:20` — errcheck: `godotenv.Load`
- `httpclienthelper/client.go:183` — errcheck: `resp.Body.Close`
- `httpclienthelper/retry.go:96` — errcheck: `resp.Body.Close`
- `mongodbhelper/repository.go:84` — errcheck: `cur.Close`
- `workflowhelper/messaging.go:77` — errcheck: `message.Unmarshal`
- `workflowhelper/messaging.go:81` — errcheck: `msg.Ack`
- `authhelper/auth.go:177`, `:181` — staticcheck SA1029: dùng `string` làm key của `context.WithValue`
- `grpcloggingmiddlewarehelper/logger.go:7-8` — staticcheck ST1019: import `interceptors/logging` hai lần
- `grpcmiddlewarehelper/recovery.go:17` — staticcheck ST1005: error string kết thúc bằng dấu câu
