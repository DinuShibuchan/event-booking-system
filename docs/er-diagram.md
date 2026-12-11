# Entity-Relationship Diagram

```mermaid
erDiagram
    VENUES ||--o{ EVENTS : hosts
    EVENTS ||--o{ BOOKINGS : receives
    ATTENDEES ||--o{ BOOKINGS : makes

    VENUES {
        bigint id PK
        varchar name
        varchar address
        int max_capacity
        timestamptz created_at
        timestamptz updated_at
    }

    EVENTS {
        bigint id PK
        varchar name
        text description
        timestamptz event_date
        varchar start_time
        varchar end_time
        bigint venue_id FK
        int total_capacity
        int available_tickets
        varchar status
        timestamptz created_at
        timestamptz updated_at
    }

    ATTENDEES {
        bigint id PK
        varchar name
        varchar email UK
        varchar phone
        timestamptz registered_at
        timestamptz updated_at
    }

    BOOKINGS {
        bigint id PK
        bigint attendee_id FK
        bigint event_id FK
        int num_tickets
        timestamptz booking_date
        varchar status
        timestamptz updated_at
    }
```
