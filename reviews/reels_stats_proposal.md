# Đề xuất API Thống kê cho Nền tảng Video Ngắn (Reels)

Tài liệu này trình bày kết quả đánh giá module Reels hiện tại và đề xuất các giải pháp thống kê theo chuẩn Senior, dựa trên quy trình nghiên cứu chiến lược.

## 🟢 PHẦN 1: Khám phá Miền (Domain Discovery)

### Hiện trạng Hệ thống
Qua phân tích mã nguồn, hệ thống đã có nền tảng vững chắc cho dashboard statistics tại `internal/service/reels/impl/reel_info_impl.service.go` và các model tại `internal/model/reel.model.go`.

**Các chỉ số đã triển khai:**
- **Overview**: Tổng Like, View, Comment, Video.
- **Content Metrics**: Phân loại nội dung (Video/Article), Trạng thái (Scheduled, Published, Pending, Rejected), Report statistics.
- **Growth Metrics**: Tốc độ tăng trưởng View, Like, Comment, User theo thời gian.
- **User Activity**: Daily/Weekly/Monthly Active Users (DAU/WAU/MAU), Top contributors.
- **Time Series**: Dữ liệu chuỗi thời gian cho các biểu đồ.

**Các lỗ hổng cần lấp đầy (Gaps):**
- **Watch Time**: Hiện đang trả về kết quả giả định (placeholder 120s). Chưa có cơ chế log thời lượng xem thực tế từng giây từ client.
- **Share tracking**: Placeholder trả về 0. Cần API để nhận sự kiện chia sẻ từ client.
- **Retention (Tỷ lệ giữ chân)**: Chưa có dữ liệu về việc người dùng xem đến điểm nào trong video (Drop-off point).
- **Traffic Sources**: Chưa biết người dùng xem video từ đâu (Feed, Search, Profile, Notification).

---

## 🟡 PHẦN 2: Các Phương án Đề xuất (Multi-Option Generation)

Dưới đây là 3 hướng đi khác nhau để nâng cấp hệ thống thống kê:

| Tiêu chí | Option A: Conservative (An toàn) | Option B: Modern (Hiện đại) | Option C: Creative (Đột phá) |
| :--- | :--- | :--- | :--- |
| **Trọng tâm** | Hoàn thiện dữ liệu cơ bản. | Tối ưu hóa Engagement & Retention. | Predictive Analytics & AI Insights. |
| **Tính năng chính** | - Log View/Share thực tế.<br>- Thống kê Watch Time cơ bản. | - Heatmap xem video (Retention curve).<br>- Phân tích nguồn Traffic.<br>- Phân tích nhân khẩu học. | - Dự báo Viral (Viral Score).<br>- Đề xuất thời điểm đăng bài tối ưu.<br>- Phân tích cảm xúc comment bằng AI. |
| **Effort** | Thấp (1-2 tuần). | Trung bình (3-4 tuần). | Cao (8 tuần+). |
| **Ưu điểm** | Nhanh, dữ liệu chính xác hơn. | Giúp nhà sáng tạo hiểu sâu về tệp fan. | Tạo lợi thế cạnh tranh cực lớn. |
| **Nhược điểm** | Thiếu chiều sâu cho Marketing. | Tốn nhiều tài nguyên lưu trữ logs. | Đòi hỏi hạ tầng Big Data/AI. |

---

## 🔵 PHẦN 3: Phân tích & Khuyến nghị (Analysis & Recommendation)

### Phân tích Trade-offs
- **Phương án A**: Là bước đi bắt buộc để dashboard hiện tại có ý nghĩa thực tế. Nếu không có Watch time và Share chính xác, các báo cáo tăng trưởng sẽ bị sai lệch.
- **Phương án B**: Cung cấp giá trị thực sự cho Nhà sáng tạo (Creators) và bộ phận Content Marketing để điều chỉnh chiến lược nội dung. Đây là chuẩn mực của các nền tảng như TikTok/Reels.
- **Phương án C**: Rất tốt nhưng có thể gây quá tải cho hệ thống hiện tại nếu cơ sở hạ tầng chưa sẵn sàng cho xử lý dữ liệu thời gian thực quy mô lớn.

### Khuyến nghị Chuyên môn
Tôi khuyến nghị kết hợp **Phương án A** và một phần của **Phương án B**. Cụ thể:

1. **Giai đoạn 1 (Cần làm ngay)**: 
    - Triển khai API `POST /reels/:id/interaction` để nhận các hành động: `share`, `save`, `report`.
    - Nâng cấp API `POST /reels/:id/notify-views` để nhận `duration_watched` (số giây đã xem) thay vì chỉ báo hiệu đã xem.
    - Cập nhật Repository để tính toán `Average Watch Time` thực tế thay vì placeholder.

2. **Giai đoạn 2 (Giá trị gia tăng)**:
    - Triển khai `Retention API`: Thống kê xem bao nhiêu % người dùng xem đến 25%, 50%, 75%, 100% video.
    - Thêm chỉ số `Audience Demographics` (Thống kê theo Vùng miền/Thiết bị) dựa trên dữ liệu User đã có.

**Tại sao phải làm?**
- **Đối với Nhà sáng tạo**: Họ cần biết tại sao video của họ không lên xu hướng (do người dùng bỏ xem ở giây thứ 3 hay do không ai chia sẻ).
- **Đối với Nền tảng**: Các chỉ số này là "nhiên liệu" cho thuật toán Recommendation hệ thống đang sử dụng (`internal/service/recommendation`). Video có tỷ lệ xem hết (Completion Rate) cao nên được đẩy lên top.

---

## 🔴 PHẦN 4: Hướng dẫn Handoff (Strategic Handoff)

Dưới đây là danh sách các API cần xây dựng:

### 1. Interaction Tracking API
- **Endpoint**: `POST /v1/reels/:id/interact`
- **Body**: `{ "action": "share" | "save" | "click_profile" | "click_tag" }`
- **Mục đích**: Theo dõi mọi điểm chạm của người dùng với video.

### 2. Heartbeat/WatchTime API (Nâng cấp)
- **Endpoint**: `POST /v1/reels/:id/watch-progress`
- **Body**: `{ "session_id": "uuid", "duration_seconds": 5, "is_finished": false }`
- **Mục đích**: Gửi dữ liệu định kỳ mỗi 5-10 giây khi người dùng đang xem để tính tổng thời lượng chính xác.

### 3. Comprehensive Creator Analytics
- **Endpoint**: `GET /v1/reels/:id/analytics`
- **Response**: Trả về dữ liệu chi tiết về Retention curve, Traffic sources cho từng video cụ thể.

---
*Tài liệu được tạo bởi Antigravity Strategic Explorer.*
