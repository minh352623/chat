# Crawler Module Documentation

## Tổng quan

Module **Crawler** được tạo để tương tác với API crawler bên ngoài, bao gồm lấy danh sách video và đánh dấu video đã được review. Module này tuân theo kiến trúc DDD (Domain-Driven Design) hiện có của dự án.

## Cấu trúc Module

### 1. Model (`internal/model/crawler.model.go`)

Định nghĩa các data structures:

- **CrawledVideo**: Thông tin chi tiết về mỗi video được crawl
  - ID, VideoID, Platform, URLs (original, storage, thumbnail)
  - Download status, publish status
  - Metadata (publish, video)
  - Timestamps

- **Pagination**: Thông tin phân trang
  - Page: số trang hiện tại
  - PageSize: kích thước trang
  - Total: tổng số records
  - TotalPage: tổng số trang

- **PublishMetadata**: Metadata từ quá trình publish lên PeerTube
- **PublishData**: Chi tiết video đã được publish
- **VideoMetadata**: Metadata gốc của video
- **CrawlerVideosResponse**: Response từ API với pagination
- **CrawlerVideoParams**: Query parameters (limit, sort_by, sort_order, page, page_size)
- **MarkVideoPreviewRequest**: Request để đánh dấu video đã review
- **MarkVideoPreviewResponse**: Response từ API mark preview

### 2. Service Interface

```go
type ICrawlerService interface {
    GetVideos(ctx context.Context, params model.CrawlerVideoParams) (*model.CrawlerVideosResponse, error)
    MarkVideoAsReviewed(ctx context.Context, videoID int, req model.MarkVideoPreviewRequest) (*model.MarkVideoPreviewResponse, error)
}
```

### 3. Service Implementation

- HTTP client với timeout 30s
- Base URL: `https://fkkocwssg00ss4kowgk4s8go.blocktrend.xyz`
- Default values: limit=50, sort_by=created_at, sort_order=desc, page=1, page_size=50
- Error handling và logging đầy đủ
- Context support cho cancellation

### 4. Controller

HTTP handlers:
- **GetVideos**: GET endpoint lấy danh sách videos với pagination
- **MarkVideoAsReviewed**: PATCH endpoint đánh dấu video đã review

### 5. Router

Route configuration:
- Public endpoints (không yêu cầu authentication)
- `GET /crawler/videos`
- `PATCH /crawler/videos/:video_id/preview`

## API Endpoints

### 1. GET /api/v1/crawler/videos

Lấy danh sách videos từ crawler API với pagination và sorting.

**Query Parameters:**
- `limit` (int, optional): Số lượng videos (1-100, default: 50)
- `sort_by` (string, optional): Trường sort (created_at | published_at, default: created_at)
- `sort_order` (string, optional): Thứ tự (asc | desc, default: desc)
- `page` (int, optional): Số trang (default: 1)
- `page_size` (int, optional): Kích thước trang (1-100, default: 50)

**Example Request:**
```bash
curl 'http://localhost:8080/api/v1/crawler/videos?limit=50&sort_by=created_at&sort_order=desc&page=1&page_size=20'
```

**Example Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 613,
      "total_page": 31
    },
    "videos": [
      {
        "id": 1836,
        "video_id": "7580676357726784786",
        "platform": "tiktok",
        "original_url": "https://www.tiktok.com/@...",
        "storage_url": "https://...",
        "thumbnail_url": "https://...",
        "is_previewed": false,
        "download_status": "completed",
        "is_published": true,
        "published_at": "2026-01-14T15:38:55.259946Z",
        "publish_metadata": { ... },
        "video_metadata": {
          "title": "...",
          "description": "...",
          "duration": 20,
          "uploader": "...",
          "artists": ["..."]
        },
        "created_at": "2026-01-14T15:32:28.912160Z"
      }
    ]
  }
}
```

### 2. PATCH /api/v1/crawler/videos/:video_id/preview

Đánh dấu video đã được review/preview.

**Path Parameters:**
- `video_id` (int, required): ID của video

**Request Body:**
```json
{
  "message": "Video marked as previewed",
  "video_id": 1833,
  "is_previewed": true
}
```

**Example Request:**
```bash
curl --location --request PATCH 'http://localhost:8080/api/v1/crawler/videos/1833/preview' \
--header 'Content-Type: application/json' \
--data '{
    "message": "Video marked as previewed",
    "video_id": 1833,
    "is_previewed": true
}'
```

**Example Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "Video marked as previewed",
    "video_id": 1833,
    "is_previewed": true
  }
}
```

## Files Created

1. `/internal/model/crawler.model.go` - Data models
2. `/internal/service/crawler/crawler.service.go` - Service interface
3. `/internal/service/crawler/impl/crawler.impl.service.go` - Service implementation
4. `/internal/controller/crawler/crawler.controller.go` - HTTP controller
5. `/internal/routers/crawler/crawler.router.go` - Router configuration
6. `/internal/routers/crawler/enter.go` - Router group

## Files Modified

1. `/internal/routers/enter.go` - Added CrawlerRouterGroup
2. `/internal/initialize/router.go` - Added crawler router initialization
3. `/internal/initialize/service.go` - Added crawler service initialization

## Features

✅ **HTTP Client**: Tích hợp HTTP client với timeout 30s
✅ **Error Handling**: Xử lý lỗi đầy đủ với logging
✅ **Context Support**: Hỗ trợ context cho request cancellation
✅ **Validation**: Validate query parameters và request body
✅ **Swagger Documentation**: API documentation hoàn chỉnh
✅ **Default Values**: Set default values cho params
✅ **Response Format**: Chuẩn hóa response format
✅ **Logging**: Log đầy đủ request/response
✅ **Pagination**: Hỗ trợ phân trang với page và page_size
✅ **Mark as Reviewed**: Đánh dấu video đã xem/review
✅ **Path Parameter Validation**: Validate video_id consistency

## Testing

Build test thành công:
```bash
go build -o /tmp/test-build ./cmd/server
```

## API Summary

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/crawler/videos` | Lấy danh sách videos với pagination |
| PATCH | `/api/v1/crawler/videos/:video_id/preview` | Đánh dấu video đã review |

## Notes

- Tất cả endpoints là **public** (không cần authentication)
- Base URL có thể được config thông qua environment variable trong future
- HTTP client có timeout 30 giây
- Struct `Video` được đổi tên thành `CrawledVideo` để tránh conflict với `Video` trong `peertube.model.go`
- Pagination response bao gồm page, page_size, total, và total_page
- Mark preview API validate video_id giữa path parameter và request body phải khớp nhau
