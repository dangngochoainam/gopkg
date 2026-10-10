# grpcclienthelper — những thứ cần cải thiện sau

Bản hiện tại cố tình tối giản: chỉ `grpc.NewClient` + insecure credentials. Mọi thứ dưới đây **chưa có**, xếp theo thứ tự ưu tiên. Mỗi mục ghi rõ *tại sao* để sau này còn cân nhắc được có thực sự cần hay không.

---

## P0 — Sẽ gây bug thật khi có nhiều hơn 2 service

### 1. Forward trace ID sang outgoing metadata

**Thiếu gì:** một `grpc.UnaryClientInterceptor` đọc `ctx.Value(commonhelper.TRACE_ID)` rồi `metadata.AppendToOutgoingContext(ctx, "traceId", v)`.

**Tại sao:** `grpcmiddlewarehelper.SetIDUnaryServerInterceptor()` chỉ đọc trace ID từ **incoming** metadata. gRPC **không tự** chuyển incoming metadata thành outgoing. Nên khi service A gọi service B, B sẽ sinh ra một trace ID mới hoàn toàn → chuỗi log bị đứt ở **mỗi hop**, mất hẳn khả năng trace một request xuyên hệ thống. Đây là lý do mạnh nhất để package này tồn tại.

**Khi nào cần:** ngay khi có service đầu tiên gọi sang service khác qua gRPC.

### 2. Default deadline

**Thiếu gì:** interceptor áp `context.WithTimeout` khi ctx chưa có deadline (chỉ rút ngắn, không được kéo dài deadline sẵn có).

**Tại sao:** gRPC không có "client timeout" toàn cục. Nếu caller quên set deadline thì RPC treo vô hạn, giữ goroutine + connection. Deadline còn được truyền xuống server qua header `grpc-timeout` để server chủ động hủy việc — không có nó thì server vẫn cày tiếp dù client đã bỏ đi.

**Khi nào cần:** trước khi lên production.

---

## P1 — Ảnh hưởng hiệu năng / vận hành khi scale

### 3. Load balancing policy

**Thiếu gì:** `grpc.WithDefaultServiceConfig(`{"loadBalancingConfig":[{"round_robin":{}}]}`)` + dùng target `dns:///host:port`.

**Tại sao:** LB mặc định là `pick_first` — mọi RPC ghim vào **một** địa chỉ duy nhất. Trên K8s với ClusterIP Service (L4), gRPC mở một HTTP/2 connection rồi giữ mãi, nên **một pod gánh toàn bộ tải** còn các replica khác nằm không. Cần headless Service + `dns:///` + `round_robin` mới phân tải được.

**Vướng ở đâu:** `GrpcClientConfig{Host, Port}` chỉ sinh ra được `host:port` trần. Target của gRPC thực chất là URI `scheme://authority/endpoint` — ngoài `dns` còn có `passthrough`, `unix`, `unix-abstract`, `xds`, và dạng chỉ định DNS server riêng (`dns://8.8.8.8/svc:8080`). Khi làm mục này sẽ phải mở rộng: hoặc thêm field `Scheme` vào struct, hoặc bổ sung một constructor nhận target string trực tiếp. Cách thứ hai gọn hơn và không phải cài lại URI parser.

**Khi nào cần:** khi service đích chạy nhiều hơn 1 replica.

### 4. Retry policy qua service config

**Thiếu gì:** `retryPolicy` per-method trong service config (`maxAttempts`, `initialBackoff`, `backoffMultiplier`, `retryableStatusCodes`).

**Tại sao:** dùng retry built-in của gRPC, **đừng** tự viết loop như `httpclienthelper`. gRPC chỉ retry khi chưa nhận byte response nào (an toàn hơn), và có **retry throttling** kiểu token bucket chống retry storm — thứ loop tự viết không có.

**Lưu ý:** chỉ retry method **idempotent**, và chỉ với status thực sự transient (`UNAVAILABLE`). Không retry `INTERNAL`, `UNKNOWN`, `DEADLINE_EXCEEDED` (đã hết ngân sách thời gian thì retry vô nghĩa).

**Khi nào cần:** khi bắt đầu thấy lỗi `UNAVAILABLE` lẻ tẻ lúc deploy/rolling update.

### 5. Keepalive

**Thiếu gì:** `grpc.WithKeepaliveParams(keepalive.ClientParameters{...})`.

**Tại sao:** NAT/load balancer cắt TCP idle mà client không hề biết → RPC kế tiếp treo đến hết deadline thay vì fail nhanh.

**Cái bẫy phải nhớ:** server grpc-go có `EnforcementPolicy.MinTime` mặc định **5 phút**. Client ping nhanh hơn ngưỡng đó sẽ bị server trả GOAWAY `"too_many_pings"` và **đóng connection** — tức là cấu hình keepalive sai còn tệ hơn không cấu hình. Giá trị ở đây phải khớp với cấu hình trong `serverhelper`, nên sửa hai nơi cùng lúc.

**Khi nào cần:** khi traffic đi qua LB/ingress/NAT, hoặc thấy RPC treo lâu bất thường.

---

## P2 — Chất lượng vận hành

### 6. Prometheus client metrics

**Thiếu gì:** `grpc_prometheus.NewClientMetrics()` + `UnaryClientInterceptor()`, song song với `NewServerMetrics()` đang dùng trong `serverhelper/grpc.go`.

**Tại sao:** hiện chỉ đo được phía server. Không có metrics phía client thì không phân biệt được "service B chậm" với "đường mạng A→B chậm". Dependency `go-grpc-prometheus` đã có sẵn trong `go.mod`.

### 7. Logging client interceptor

**Thiếu gì:** `logging.UnaryClientInterceptor(...)` từ `go-grpc-middleware/v2`, dùng lại `grpcloggingmiddlewarehelper.InterceptorZapLogger`.

**Tại sao:** log được RPC đi ra, kèm trace ID. Thứ tự chain quan trọng: interceptor gắn metadata (mục 1) phải đứng **trước** logging thì log mới thấy trace ID.

### 8. Message size

**Thiếu gì:** option cho `grpc.MaxCallRecvMsgSize` / `MaxCallSendMsgSize`.

**Tại sao:** client mặc định nhận tối đa **4MB**, server cũng 4MB. Lệch cấu hình giữa hai bên sinh ra lỗi `ResourceExhausted` rất khó truy nguyên vì thông báo không nói rõ bên nào chặn.

### 9. TLS tường minh

**Thiếu gì:** option `WithTLS(...)` thay vì để caller tự truyền `grpc.WithTransportCredentials`.

**Tại sao:** hiện tại insecure là mặc định ngầm. Chấp nhận được cho traffic nội bộ, nhưng khi có traffic qua biên (hoặc yêu cầu mTLS) thì cần làm cho lựa chọn bảo mật hiện rõ ở call site, tránh vô tình chạy plaintext ở production.

---

## Những thứ **cố tình không làm**

| Thứ | Lý do bỏ qua |
|---|---|
| `grpc.WithBlock()` / connect lúc startup | `grpc.NewClient` **ignore** hoàn toàn `WithBlock`, `WithTimeout`, `FailOnNonTempDialError`. Ngoài ra bắt service A không boot được khi B chưa lên là coupling sai. |
| Connection pool | HTTP/2 multiplexing cho phép hàng trăm RPC trên một connection. `ClientConn` tự quản subchannel và tự reconnect. Pool là thừa. |
| `wait_for_ready = true` | Mặc định `false` cho fail-fast bằng `UNAVAILABLE`. Bật lên sẽ khiến RPC chờ im lặng đến hết deadline, che giấu sự cố hạ tầng. |
| Wrap error | Lỗi gRPC luôn là `status.Status`. Bọc lại làm caller mất `status.Code()`, không phân biệt được lỗi hạ tầng với lỗi nghiệp vụ. |
| Tắt idle timeout | Mặc định 30 phút: connection không có RPC sẽ đóng transport và tự dựng lại khi cần. Đây là hành vi tốt, không nên tắt. |

---

## Ràng buộc luôn đúng, đừng phá

- **Một `ClientConn` cho mỗi service đích, tạo một lần lúc bootstrap** (singleton trong Dig). Tuyệt đối không tạo per-request.
- Typed stub (`pb.NewXClient(cc)`) thì rẻ — tạo thoải mái. `ClientConn` mới là thứ đắt.
- Luôn `cc.Close()` lúc shutdown, cắm vào `serverhelper/graceful_shutdown.go`.
