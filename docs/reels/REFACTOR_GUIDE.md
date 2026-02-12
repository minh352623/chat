# Hướng Dẫn Refactor Module Reels

Tài liệu này cung cấp hướng dẫn chi tiết cho các thành viên trong đội ngũ phát triển để thực hiện tái cấu trúc (refactor) module `reels` dựa trên kết quả audit định kỳ. Mục tiêu là cải thiện tính module hóa, hiệu năng và khả năng bảo trì của hệ thống.

## 1. Tóm Tắt Phát Hiện Từ Audit (Key Findings)

Dựa trên quá trình audit, chúng ta đã xác định được 5 nhóm vấn đề chính cần giải quyết:
1.  **Code Bloat**: Các file Controller, Service và Repository vượt quá 2000 dòng code.
2.  **N+1 Queries**: Lấy danh sách reels thực hiện quá nhiều truy vấn database/redis riêng lẻ.
3.  **Concurrency Safety**: Xử lý Goroutine chưa bắt lỗi (error handling) triệt để.
4.  **Vi phạm SRP/ISP**: Interface quá lớn và các tầng xử lý quá nhiều nhiệm vụ không liên quan.
5.  **Bảo mật & Middleware**: Phân quyền chưa chặt chẽ cho một số endpoint dashboard.

## 2. Hướng Dẫn Refactor Chi Tiết

### 2.1. Tái Cấu Trúc Tầng Repository (Split Repository)
**Vấn đề**: `reel.repository.go` quá lớn, chứa cả logic stats, schedule, và core info.
**Giải pháp**:
- Chia nhỏ `IReelRepository` thành các interface chuyên biệt:
    - `IReelCoreRepository`: Các tác vụ CRUD cơ bản cho Reels.
    - `IReelStatsRepository`: Xử lý likes, views, comments stats.
    - `IReelScheduleRepository`: Quản lý lập lịch (scheduling).
- Tách file tương ứng: `reel_core.repository.go`, `reel_stats.repository.go`, `reel_schedule.repository.go`.

### 2.2. Tối Ưu Hiệu Năng (Batch Processing)
**Vấn đề**: Các hàm `GetReels...` đang lặp qua từng reel để lấy stats/owner, gây ra hàng chục query database trong một request.
**Giải pháp**:
- Tuyệt đối không gọi hàm "GetOne" bên trong vòng lặp.
- Sử dụng toán tử `$in` của MongoDB để fetch dữ liệu theo lô (Batch).
- Ví dụ:
  ```go
  // Thay vì lấy stats từng cái:
  for _, r := range reels { stats := repo.GetStats(r.ID) } 
  
  // Hãy lấy tất cả stats của danh sách ID:
  statsMap := repo.GetStatsByIDs(ids) 
  ```

### 2.3. Xử Lý Lỗi Trong Goroutines (Errgroup)
**Vấn đề**: Sử dụng `sync.WaitGroup` hoặc goroutine rời rạc không bắt được lỗi.
**Giải pháp**:
- Sử dụng `golang.org/x/sync/errgroup` cho mọi tác vụ chạy song song cần kết quả.
- Đảm bảo mọi goroutine đều có `defer recover()` để tránh panic hệ thống và trả về lỗi qua channel/errgroup.

### 2.4. Phân Tách Logic Controller (Sử Dụng Binding)
**Vấn đề**: Tầng Controller thực hiện map dữ liệu thủ công từ form/json (manual mapping).
**Giải pháp**:
- Tận dụng tối đa `ctx.ShouldBindJSON` hoặc `ctx.ShouldBindQuery`.
- Định nghĩa Struct tag `json` và `form` đầy đủ trong tầng `model`.
- Di chuyển toàn bộ logic mapping phức tạp xuống tầng `mapper`.

### 2.5. Bảo Mật & Phân Quyền (RBAC)
**Vấn đề**: Endpoint dashboard thiếu `RequirePermission`.
**Giải pháp**:
- Rà soát `reel.router.go` và đảm bảo các endpoint quan trọng (Approve, Reject, Publish) đều được bao bọc bởi middleware kiểm tra quyền.
- Sử dụng đồng nhất một loại Middleware `JWTAuth`.

## 3. Quy Trình Thực Hiện (Phases)

### Phase 1: Tầng Data & Model (Thấp nhất)
- Chia nhỏ Repository.
- Định nghĩa lại các Interface và tách file.
- Chuẩn hóa các Struct Model (JSON tags).

### Phase 2: Tầng Logic (Service)
- Cập nhật Service Implementation để tương ứng với Repository mới.
- Fix lỗi N+1 Query bằng cách implement Batch Fetching.
- Áp dụng `errgroup` cho các task song song.

### Phase 3: Tầng Controller & Router
- Refactor Controller sang hướng Binding tự động.
- Cập nhật Router với phân quyền chặt chẽ hơn.
- Cập nhật tài liệu Swagger tương ứng.

## 4. Kiểm Soát Chất Lượng (QA)

Mọi thay đổi cần vượt qua:
1.  **Compilation**: `go build ./...`
2.  **Unit Tests**: Đảm bảo logic core không thay đổi.
3.  **Benchmarking**: Kiểm tra thời gian response sau khi fix N+1 Query.

---
*Tài liệu này là bắt buộc tuân thủ khi thực hiện refactor module Reels.*
