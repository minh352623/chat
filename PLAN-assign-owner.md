# PLAN-assign-owner: Chiến lược Triển khai API Chuyển nhượng Quyền sở hữu

Tài liệu này mô tả kế hoạch thêm tính năng cho phép Chủ sở hữu (Owner) hiện tại của một nhóm chat chuyển nhượng quyền sở hữu cho một thành viên khác.

## 1. Mục tiêu
- Cung cấp API để chuyển nhượng `OwnerID` của phòng chat.
- Cập nhật vai trò (Role) trong bảng `chat_room_users` (Chủ cũ -> Member, Chủ mới -> Owner).
- Đảm bảo tính bảo mật và toàn vẹn dữ liệu.

## 2. Chuỗi Phụ thuộc (Dependency Chain)
`VO` -> `Repository` -> `Service` -> `Controller` -> `Routing`

## 3. Phân chia Giai đoạn (Phases)

### Giai đoạn 1: Discovery & Model (Hoàn thành)
- [x] Review `ChatRoom` và `ChatRoomUser` models.
- [x] Xác định các hằng số Role: `RoleOwner (2)`, `RoleMember (0)`.

### Giai đoạn 2: Data Access Layer (Repository)
- **File**: `internal/repo/chat_room.repository.go`
- **Thay đổi**: Thêm phương thức `UpdateOwner(ctx context.Context, roomID, ownerID string) error`.

### Giai đoạn 3: Business Logic Layer (Service)
- **File**: `internal/service/chat/group_chat.service.go` (Interface)
- **File**: `internal/service/chat/impl/group_chat.impl.service.go` (Implementation)
- **Thay đổi**:
    - Thêm `AssignOwner` vào interface.
    - Triển khai logic:
        1. Kiểm tra phòng chat tồn tại.
        2. Xác thực người gọi là Owner hiện tại.
        3. Kiểm tra người nhận có phải là thành viên Active không.
        4. Thực hiện transaction (hoặc cập nhật tuần tự) cho `chat_rooms` và `chat_room_users`.

### Giai đoạn 4: API Layer (Controller & VOs)
- **File**: `internal/vo/chat.go`
- **File**: `internal/controller/group_chat/group_chat.controller.go`
- **Thay đổi**:
    - Thêm `AssignOwnerReq` vào VO.
    - Thêm function `AssignOwner` vào controller.
    - Đăng ký route: `PUT /chat/groups/:id/assign-owner`.

## 4. Kế hoạch Xác minh (Verification Plan)

### Kiểm tra Tự động (Automated)
- Chạy `go build ./...` để đảm bảo không lỗi biên dịch.

### Kiểm tra Thủ công (Manual)
1. Tạo một nhóm chat mới (bạn là Owner).
2. Thêm một thành viên khác vào nhóm.
3. Gọi API `/chat/groups/{id}/assign-owner` với `new_owner_id` là ID của thành viên đó.
4. Kiểm tra lại thông tin phòng chat (GetGroupRoom) để xác nhận `IsOwner` đã thay đổi.
5. Kiểm tra quyền của chủ cũ (không còn quyền Kick/Approve...).

> [!IMPORTANT]
> Việc chuyển nhượng Owner là hành động không thể hoàn tác bởi chủ cũ. Cần đảm bảo `new_owner_id` hợp lệ và đang ở trạng thái `Active`.
