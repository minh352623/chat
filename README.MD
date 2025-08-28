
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

    CHATROOMS ||--o{ MESSAGES : contains
```

erDiagram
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
        []Reply replies
        Timestamp created_at
        Timestamp updated_at
    }
    
    REPLY {
        ObjectId _id PK
        ObjectId commenter_id FK
        String content
        []Reply replies
        Timestamp created_at
        Timestamp updated_at
    }

    POST ||--o{ COMMENT : has
    COMMENT ||--o{ REPLY : has

## 4. System Architecture

```mermaid
sequenceDiagram
    participant Student as Student/Client
    participant Backend as Backend API
    participant NATS as NATS Broker
    participant Worker as Worker Service
    participant DB as Database
    participant Cache as Redis Cache
    participant Centrifugo as Centrifugo (Realtime)

    Student->>Backend: Send chat message
    Backend->>NATS: Publish message to NATS (topic: chat.room_id)
    Backend-->>Student: Ack: "Message sent" (fast response)

    NATS->>Worker: Deliver message to worker
    Worker->>DB: Save message to database
    Worker->>Cache: Update cache (optional)
    Worker->>Centrifugo: Push message to clients in room

    Centrifugo->>Student: Realtime message received
```