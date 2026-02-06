# Kế hoạch tích hợp TargetUrl và Cập nhật Logic Invite Link

Việc thêm field `TargetUrl` vào `ApplicationDto` cho phép cấu hình URL đích linh hoạt cho từng ứng dụng khi tạo link mời.

## Các thay đổi đề xuất

### 1. `internal/service/chat/impl/group_chat.impl.service.go`
- Cập nhật struct `groupChatServiceImpl` để chứa `application.IApplicationInfo`.
- Cập nhật hàm khởi tạo `NewGroupChatServiceImpl` để nhận `application.IApplicationInfo`.
- Trong hàm `createShortLink`, sử dụng `applicationInfo.GetApplicationByKey(ctx, apiKey)` để lấy thông tin ứng dụng.
- Thay thế URL đích hardcoded `yaah://callback??data=%s` bằng `TargetUrl` từ cấu hình ứng dụng.
  - Logic: `target := fmt.Sprintf("%s?data=%s", app.TargetUrl, base64Data)` (hoặc giữ nguyên định dạng nếu cần).

### 2. `internal/initialize/service.go`
- Truyền `iApplicationInfo` vào hàm tạo `chat.InitGroupChatService`.

## Kế hoạch kiểm thử

### Kiểm thử thủ công
- Sử dụng API `GenerateInviteLink` với các `apiKey` khác nhau.
- Kiểm tra xem link ngắn được tạo ra có dẫn đến đúng `TargetUrl` đã cấu hình trong ứng dụng hay không.
- Kiểm tra trường hợp ứng dụng không có `TargetUrl` (sử dụng giá trị mặc định).

## Câu hỏi làm rõ
1. Định dạng URL đích mong muốn là gì? Hiện tại đang là `yaah://callback??data=%s`. Nếu `TargetUrl` là `yaah://callback`, tôi nên dùng `?data=` hay `??data=`?
2. Có cần giá trị mặc định nếu `TargetUrl` trong config trống không?
