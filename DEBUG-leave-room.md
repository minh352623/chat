# Debug Report: LeaveRoom API Error

### Root Cause
Lỗi "multi-key map passed in for ordered parameter sort" xảy ra do hàm `GetMembersByRoomID` trong `chat_room_user.repository.go` sử dụng `bson.M` (một map không có thứ tự) để truyền vào phương thức `SetSort` với nhiều khóa (`role` và `joined_at`). MongoDB driver v2 yêu cầu sử dụng `bson.D` (một slice của các struct, có thứ tự) cho các tham số sắp xếp đa khóa.

### The Fix
Chuyển đổi `bson.M` thành `bson.D` trong phương thức `GetMembersByRoomID`.

```diff
- opts := options.Find().SetSort(bson.M{"role": -1, "joined_at": 1})
+ opts := options.Find().SetSort(bson.D{{"role", -1}, {"joined_at", 1}})
```

### Verification
- [ ] Chạy lệnh `go build` để xác nhận tính đúng đắn về cú pháp.
- [ ] Người dùng kiểm tra lại API `LeaveRoom`.
