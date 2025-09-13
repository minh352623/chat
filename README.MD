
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
        Array replies
        Timestamp created_at
        Timestamp updated_at
    }
    
    REPLY {
        ObjectId _id PK
        ObjectId commenter_id FK
        String content
        Array replies
        Timestamp created_at
        Timestamp updated_at
    }

    CHATROOMS ||--o{ MESSAGES : contains
    POST ||--o{ COMMENT : has
    COMMENT ||--o{ REPLY : has
```

## 4. System Architecture Send Message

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

## 5. System Architecture Status Online / Offline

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