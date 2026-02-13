# PLAN-group-chat-realtime-notifications.md

Tài liệu này phác thảo kế hoạch chiến lược để tích hợp thông báo socket thời gian thực vào các hoạt động quản lý thành viên trong Group Chat.

## 1. Mục tiêu
Cập nhật các hàm quản lý thành viên trong `internal/service/chat/impl/group_chat.impl.service.go` để gửi thông báo socket tới các thành viên liên quan, đảm bảo trải nghiệm người dùng mượt mà và tức thời.

## 2. Các hàm bị ảnh hưởng & Hành động thông báo
Chúng ta sẽ sử dụng `consts.TransactionTypeChat` và thêm một trường `action` để phân biệt các loại sự kiện.

| Hàm | Đối tượng nhận thông báo | Trường `action` | Nội dung thông báo |
| :--- | :--- | :--- | :--- |
| `JoinGroup` / `JoinByInviteCode` | Toàn bộ thành viên hiện tại (đặc biệt Owner/Admin) | `member_joined` | "Người dùng X đã tham gia nhóm" |
| `LeaveRoom` | Toàn bộ thành viên còn lại | `member_left` | "Người dùng X đã rời nhóm" |
| `KickMember` | Người bị kick và toàn bộ thành viên còn lại | `member_kicked` | "Người dùng X đã bị mời ra khỏi nhóm" |
| `ApproveMember` | Người được duyệt và toàn bộ thành viên hiện tại | `member_approved` | "Yêu cầu tham gia của X đã được duyệt" |
| `RejectMember` | Người bị từ chối | `member_rejected` | "Yêu cầu tham gia của bạn đã bị từ chối" |
| `AssignOwner` | Toàn bộ thành viên | `ownership_transferred` | "X hiện là chủ sở hữu mới của nhóm" |

## 3. Cấu trúc Dữ liệu Thông báo (Socket Payload)
Dựa trên mẫu từ `SendMessage` và `UnsendMessage`, payload sẽ có dạng:

```go
map[string]interface{}{
    "channel": "user:" + userID,
    "data": map[string]interface{}{
        "transaction_type": consts.TransactionTypeChat,
        "action":           "{action_name}",
        "room_id":          roomID,
        "detail":           map[string]interface{}{
            "user_id": userID,
            "room_id": roomID,
            // Thêm các thông tin bổ sung tùy theo hành động
        },
        "message":          "{human_readable_message}",
        "success":          true,
    },
    "timestamp": time.Now().Unix(),
}
```

## 4. Các bước triển khai (Phase-by-Phase)

### Phase 1: Chuẩn bị & Tiện ích (Preparation)
- Xác định danh sách thành viên cần thông báo cho từng hành động.
- Tạo một hàm helper nội bộ (private method) trong `groupChatServiceImpl` để gửi thông báo (ví dụ: `notifyChatEvent`).

### Phase 2: Cập nhật Group Join & Leave
- Cập nhật `JoinGroup` và `JoinByInviteCode`.
- Cập nhật `LeaveRoom`.

### Phase 3: Cập nhật Quản lý Thành viên (Admin Actions)
- Cập nhật `ApproveMember` và `RejectMember`.
- Cập nhật `KickMember`.
- Cập nhật `AssignOwner`.

## 5. Rủi ro & Lưu ý (IMPORTANT/WARNING)

> [!IMPORTANT]
> **Hiệu năng**: Các thao tác gửi socket nên được thực hiện trong goroutine (fire-and-forget) để không làm chậm logic xử lý chính của DB.

> [!WARNING]
> **Tính Bảo mật**: Cần đảm bảo thông báo chỉ được gửi tới những người thực sự có quyền truy cập vào Room Chat đó.

## 6. Kế hoạch xác minh (Verification Plan)

### Kiểm thử Thủ công
1. Sử dụng 2 accounts (User A và User B).
2. Mở tab Network/WS hoặc công cụ monitor Socket.
3. User A thực hiện action (ví dụ: Kick User B).
4. Kiểm tra User B nhận được packet socket với `action`: `member_kicked`.
5. Kiểm tra các thành viên khác trong nhóm cũng nhận được thông báo tương tự.

---
*Created by Antigravity Strategic Planner.*
