## 1. System Diagram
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