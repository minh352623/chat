
# Chat System Design with MongoDB

## 1. Overview

This system supports 1-1 and group chats with real-time delivery using **NATS** and **Centrifugo**. All messages are persisted in MongoDB, with optional caching via Redis.

*Hệ thống này hỗ trợ chat 1-1 và group với push realtime qua **NATS** và **Centrifugo**. Tin nhắn được lưu trong MongoDB, cache tùy chọn qua Redis.*

## 2. MongoDB Schema

### 2.1 ChatRooms Collection

| Field | Type | Description |
|-------|------|-------------|
| _id | ObjectId | Primary key |
| participants | Array of strings | List of user IDs in this room |
| room_type | String | "one_to_one" or "group" |
| name | String | Optional, group name |
| created_at | Timestamp | Room creation time |

**Example Document / Ví dụ**

```json
{
  "_id": "6467fabc1234",
  "participants": ["user1", "user2", "user3"],
  "room_type": "group",
  "name": "Math Study Group",
  "created_at": "2025-08-26T10:00:00Z"
}
```

### 2.2 Messages Collection

| Field | Type | Description |
|-------|------|-------------|
| _id | ObjectId | Primary key |
| room_id | ObjectId | Foreign key to ChatRooms |
| sender_id | String | User ID of sender |
| content | String | Message text |
| timestamp | Timestamp | Message sent time |
| attachments | Array | Optional, files/images |

**Collection Configuration**

```javascript
db.createCollection("messages", {
  timeseries: {
    timeField: "timestamp",
    metaField: "room_id",
    granularity: "seconds"
  }
})
```

## 3. Data Model

### 3.1 Comment System với Nested Set Model

Hệ thống comment sử dụng **Nested Set Model** để tối ưu hóa việc truy vấn cây comment phức tạp. Mỗi comment có 2 trường quan trọng:
- `lft` (left): Giá trị bên trái trong cây
- `rgt` (right): Giá trị bên phải trong cây

**Ưu điểm của Nested Set Model:**
- Truy vấn tất cả descendants của một node chỉ cần 1 query
- Truy vấn ancestors của một node chỉ cần 1 query  
- Tính toán depth level hiệu quả
- Phù hợp với cây comment có nhiều level

**Ví dụ cấu trúc cây comment:**
```
Post
├── Comment A (lft:1, rgt:6)
│   ├── Reply A1 (lft:2, rgt:3)
│   └── Reply A2 (lft:4, rgt:5)
└── Comment B (lft:7, rgt:8)
```

### 3.2 Redis Caching Strategy

**Redis Hash** - Lưu trữ số lượt like/comment:
```
Key: post:stats:{post_id}
Fields: 
  - likes: "123"
  - comments: "45"
  - views: "1000"
```

**Redis Set** - Lưu trữ danh sách user đã like:
```
Key: post:likes:{post_id}
Members: ["user1", "user2", "user3"]
```

**Redis Pipeline** - Batch operations để tối ưu performance:
- Cập nhật multiple counters cùng lúc
- Giảm network round-trips
- Đảm bảo atomicity

```mermaid
erDiagram
    CHATROOMS {
        ObjectId _id PK
        String[] participants
        String logo
        String name
        Timestamp created_at
    }

    MESSAGES {
        ObjectId _id PK
        ObjectId room_id FK
        String sender_id
        String content
        Timestamp timestamp
        String type
    }

    POST {
        ObjectId _id PK
        String user_id
        String content
        Timestamp created_at
        Timestamp updated_at
        String status
    }
    
    COMMENT {
        ObjectId _id PK
        ObjectId post_id FK
        String commenter_id
        String content
        Number lft
        Number rgt
        Number depth
        Timestamp created_at
        Timestamp updated_at
    }

    CHATROOMS ||--o{ MESSAGES : contains
    POST ||--o{ COMMENT : has
    COMMENT ||--o{ COMMENT : replies
```

## 4. Comment System Architecture

### 4.1 Nested Set Model Operations

**Thêm comment mới:**
```javascript
// 1. Tìm parent comment (nếu có)
// 2. Cập nhật lft, rgt của tất cả nodes bị ảnh hưởng
// 3. Insert comment mới với lft, rgt phù hợp

// Ví dụ: Thêm reply vào Comment A (lft:1, rgt:6)
// Cần cập nhật: Comment A (1,8), Comment B (9,10)
// Insert reply mới: (2,3)
```

**Truy vấn tất cả replies của một comment:**
```javascript
// Lấy tất cả descendants của comment có lft=1, rgt=6
db.comments.find({
  post_id: ObjectId("..."),
  lft: { $gt: 1 },
  rgt: { $lt: 6 }
}).sort({ lft: 1 })
```

**Truy vấn ancestors của một comment:**
```javascript
// Lấy tất cả ancestors của comment có lft=2, rgt=3
db.comments.find({
  post_id: ObjectId("..."),
  lft: { $lt: 2 },
  rgt: { $gt: 3 }
}).sort({ lft: 1 })
```

### 4.2 Redis Operations cho Like/Comment Counting

**Cấu trúc Redis Keys:**
```
post:stats:{post_id}     # Hash: likes, comments, views
post:likes:{post_id}     # Set: user_ids đã like
post:comments:{post_id}  # Set: comment_ids (optional)
user:likes:{user_id}     # Set: post_ids user đã like
```

**Like/Unlike Operations:**
```go
// Like một post
func LikePost(userID, postID string) error {
    pipe := redis.Pipeline()
    
    // Kiểm tra user đã like chưa
    exists := pipe.SIsMember(ctx, "post:likes:"+postID, userID)
    
    if !exists.Val() {
        // Chưa like -> thêm like
        pipe.HIncrBy(ctx, "post:stats:"+postID, "likes", 1)
        pipe.SAdd(ctx, "post:likes:"+postID, userID)
        pipe.SAdd(ctx, "user:likes:"+userID, postID)
    } else {
        // Đã like -> unlike
        pipe.HIncrBy(ctx, "post:stats:"+postID, "likes", -1)
        pipe.SRem(ctx, "post:likes:"+postID, userID)
        pipe.SRem(ctx, "user:likes:"+userID, postID)
    }
    
    _, err := pipe.Exec(ctx)
    return err
}
```

**Batch Update Counters:**
```go
// Cập nhật multiple counters cùng lúc
func UpdatePostStats(postID string, stats map[string]int64) error {
    pipe := redis.Pipeline()
    
    for field, increment := range stats {
        pipe.HIncrBy(ctx, "post:stats:"+postID, field, increment)
    }
    
    // Set TTL cho cache
    pipe.Expire(ctx, "post:stats:"+postID, 24*time.Hour)
    
    _, err := pipe.Exec(ctx)
    return err
}
```

**Lấy thống kê post:**
```go
func GetPostStats(postID string) (map[string]string, error) {
    return redis.HGetAll(ctx, "post:stats:"+postID).Result()
}

func IsUserLikedPost(userID, postID string) (bool, error) {
    return redis.SIsMember(ctx, "post:likes:"+postID, userID).Result()
}
```

## 5. Performance Benefits & Best Practices

### 5.1 Nested Set Model Benefits
- **Query Performance**: O(1) để lấy tất cả descendants/ancestors
- **Memory Efficient**: Không cần recursive queries
- **Scalable**: Hoạt động tốt với cây comment sâu nhiều level
- **Consistent**: Dễ dàng maintain data integrity

### 5.2 Redis Caching Benefits  
- **High Performance**: Sub-millisecond response time cho like/comment counts
- **Atomic Operations**: Pipeline đảm bảo consistency
- **Memory Efficient**: Hash và Set structures tối ưu memory usage
- **Scalable**: Horizontal scaling với Redis Cluster

### 5.3 Best Practices
1. **Nested Set Model**:
   - Luôn update lft/rgt trong transaction
   - Sử dụng batch operations khi có thể
   - Index trên (post_id, lft, rgt) để tối ưu queries

2. **Redis Operations**:
   - Sử dụng Pipeline cho batch operations
   - Set TTL phù hợp cho cache keys
   - Monitor memory usage và implement eviction policies
   - Sử dụng Redis Cluster cho high availability

## 6. System Architecture Send Message

```mermaid
sequenceDiagram
    participant Student as Student/Client
    participant Backend as Backend API
    participant NATS as NATS Broker
    participant Worker as Worker Service
    participant DB as Database
    participant Cache as Redis Cache
    participant Centrifugo as Centrifugo (Realtime)
    participant FCM as Firebase Cloud Messaging (FCM)

    Student->>Backend: Send chat message
    Backend->>NATS: Publish message to NATS (topic: chat.room_id)
    Backend-->>Student: Ack: "Message sent" (fast response)

    NATS->>Worker: Deliver message to worker
    Worker->>DB: Save message to database
    Worker->>Cache: Update cache (optional)
    
    Worker->>Centrifugo: Check if user is online
    alt User is online
        Centrifugo->>Student: Realtime message received
    else User is offline
        Worker->>FCM: Send push notification to user
        FCM->>Student: Push notification received
    end
```

## 7. System Architecture Status Online / Offline

```mermaid
sequenceDiagram
    autonumber
    participant C as Client App (Web/Mobile)
    participant G as Go API (Auth/Webhook)
    participant F as Centrifugo (WS + Presence)
    participant M as MongoDB (users,last_seen)
    participant N as NATS (presence.update)

    Note over C: User mở app / cần realtime
    C->>G: POST /auth/token (userId, deviceId)
    G-->>C: 200 JWT (centrifugo claims: sub=userId, exp, info)
    C->>F: CONNECT (WebSocket + JWT)
    F-->>C: CONNECTED (presence snapshot optional)
    F->>G: Webhook: connect{userId, connId, ua, ip}
    G->>M: upsert users{_id=userId, online=true, last_seen=now()}
    G->>N: publish presence.update{userId, status:"online", at, connId}
    par Subscribe channels
        C->>F: SUBSCRIBE user:{userId}
        C->>F: SUBSCRIBE conv:{convId...}
    and Presence fanout
        F-->>C: join events / presence (others may see dot green)
    end

    Note over C,F: Trong phiên hoạt động bình thường (heartbeat/keepalive)
    rect rgb(245,245,245)
        Note over C,F: Network hiccup hoặc user đóng app
        C -x F: WS disconnect (network/app closed)
        F->>G: Webhook: disconnect{userId, connId, reason}
        G->>G: start grace timer (e.g., 10–15s)
        G->>F: Presence API: get user connections (sau grace)
        alt Still has other active connections (multi-device)
            F-->>G: connections > 0
            G->>G: Do nothing (giữ online)
        else No active connections
            F-->>G: connections == 0
            G->>M: update users{online=false, last_seen=now()}
            G->>N: publish presence.update{userId, status:"offline", at}
            Note over F: (Optional) Notify via conv:{convId} for UI refresh
        end
    end

    rect rgb(235,245,255)
        Note over C,F: Reconnect (app foreground lại)
        C->>F: CONNECT (JWT cũ/renew)
        F->>G: Webhook: connect{userId,newConnId}
        G->>M: upsert users{online=true, last_seen=now()}
        G->>N: publish presence.update{userId, status:"online", at}
    end

    Note over N: NATS dùng cho nội bộ: metrics, audit, fanout đến services khác
```

## 8. Implementation Notes cho Team

### 8.1 Nested Set Model Implementation

**Khi thêm comment mới:**
```go
func AddComment(postID, parentID, userID, content string) error {
    session, err := mongoClient.StartSession()
    if err != nil {
        return err
    }
    defer session.EndSession(context.Background())
    
    return mongo.WithSession(context.Background(), session, func(sc mongo.SessionContext) error {
        return sc.WithTransaction(sc, func(sc mongo.SessionContext) (interface{}, error) {
            if parentID == "" {
                // Root comment - tìm max rgt trong post
                maxRgt := getMaxRgtForPost(sc, postID)
                newLft := maxRgt + 1
                newRgt := maxRgt + 2
                
                comment := Comment{
                    PostID: postID,
                    UserID: userID,
                    Content: content,
                    Lft: newLft,
                    Rgt: newRgt,
                    Depth: 0,
                }
                return insertComment(sc, comment)
            } else {
                // Reply comment - cập nhật parent và siblings
                return addReplyComment(sc, postID, parentID, userID, content)
            }
        })
    })
}
```

**Khi xóa comment:**
```go
func DeleteComment(commentID string) error {
    // 1. Lấy thông tin comment (lft, rgt, post_id)
    // 2. Xóa tất cả descendants
    // 3. Cập nhật lft/rgt của các nodes bị ảnh hưởng
    // 4. Xóa comment chính
}
```

### 8.2 Redis Implementation

**Khởi tạo Redis Service:**
```go
type RedisService struct {
    client *redis.Client
}

func NewRedisService(addr string) *RedisService {
    rdb := redis.NewClient(&redis.Options{
        Addr: addr,
        DB:   0,
    })
    return &RedisService{client: rdb}
}
```

**Comment Counting với Redis:**
```go
func (r *RedisService) IncrementCommentCount(postID string) error {
    pipe := r.client.Pipeline()
    pipe.HIncrBy(context.Background(), "post:stats:"+postID, "comments", 1)
    pipe.Expire(context.Background(), "post:stats:"+postID, 24*time.Hour)
    _, err := pipe.Exec(context.Background())
    return err
}
```

### 8.3 Database Indexes

**MongoDB Indexes cần thiết:**
```javascript
// Comments collection
db.comments.createIndex({ "post_id": 1, "lft": 1, "rgt": 1 })
db.comments.createIndex({ "post_id": 1, "created_at": -1 })
db.comments.createIndex({ "user_id": 1, "created_at": -1 })

// Posts collection  
db.posts.createIndex({ "user_id": 1, "created_at": -1 })
db.posts.createIndex({ "status": 1, "created_at": -1 })
```

### 8.4 Monitoring & Metrics

**Redis Metrics cần monitor:**
- Memory usage per key pattern
- Hit/miss ratio cho cache
- Pipeline execution time
- Connection pool utilization

**MongoDB Metrics:**
- Query execution time cho Nested Set operations
- Index usage statistics
- Transaction success/failure rates
 
## 9. Reels

### 9.1 Tổng quan

- Tạo reels qua `POST /reels` (multipart/form-data) với các trường: `content`, `title`, `media[]`, `thumbnail`, `sound`, `info`, `value`, `description`, `tags[]`, `participants[]`, `status`, `scheduled_at`, `is_allow_comment`, `api_key`.
- Controller: `internal/controller/reels/reel.controller.go:481` xử lý bind form-data và gọi service tạo reels.
- Service tạo reels: `internal/service/reels/impl/reel_handle_impl.service.go:30`.

### 9.2 Hiện trạng upload

- Media/thumbnail được upload lên Web3.Storage, sau đó lưu URL vào reel.
- Tham chiếu: `internal/service/reels/impl/reel_handle_impl.service.go:42` và upload ảnh tại `internal/service/reels/impl/reel_handle_impl.service.go:66`.

### 9.3 Flow tạo Reels (PeerTube)

```mermaid
sequenceDiagram
    autonumber

    participant U as User
    participant FE as Frontend
    participant BE as Backend
    participant DB as Database
    participant PT as PeerTube

    %% User initiates reels creation
    U->>FE: Click “Create Reels”
    FE->>BE: Request: Create Reels

    %% Check PeerTube account mapping
    BE->>DB: Query user→PeerTube mapping
    DB-->>BE: Return mapping OR null

    alt User already has PeerTube account
        BE-->>BE: Use existing PeerTube credentials
    else User does NOT have PeerTube account
        BE->>PT: Create PeerTube user (username/password)
        PT-->>BE: Return pt_userId + credentials
        BE->>DB: Save new user→PeerTube mapping
        DB-->>BE: Mapping saved
    end

    %% Request upload session
    BE->>PT: Request upload token / video session
    PT-->>BE: Return uploadUrl + videoId

    BE-->>FE: Response uploadUrl + videoId

    BE-->>FE: Reels created successfully 🎉
    FE-->>U: Show newly published reels 🚀
```
