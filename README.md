# TPA Web — Architecture & Documentation

A Twitter/X-like social media platform built with a microservices architecture, gRPC for inter-service communication, and a Svelte frontend.

---

## Table of Contents

- [Tech Stack](#tech-stack)
- [Service Architecture Diagram](#service-architecture-diagram)
- [Services Overview](#services-overview)
  - [API Gateway](#api-gateway)
  - [Auth Service](#auth-service)
  - [User Service](#user-service)
  - [Thread Service](#thread-service)
  - [Interaction Service](#interaction-service)
  - [Message Service](#message-service)
  - [Notification Service](#notification-service)
  - [Admin Service](#admin-service)
  - [Community Service](#community-service)
  - [Supabase Service](#supabase-service)
  - [Mail Service](#mail-service)
  - [AI Service](#ai-service)
- [Data Flow](#data-flow)
  - [Authentication Flow](#authentication-flow)
  - [Thread Creation Flow](#thread-creation-flow)
  - [Like / Interaction Flow](#like--interaction-flow)
  - [Real-time Messaging Flow](#real-time-messaging-flow)
  - [Notification Flow](#notification-flow)
- [API Routes](#api-routes)
- [Frontend](#frontend)
- [Infrastructure](#infrastructure)
- [Getting Started](#getting-started)

---

## Tech Stack

| Layer          | Technology                   |
| -------------- | ---------------------------- |
| Frontend       | Svelte 5, TypeScript, Vite   |
| API Gateway    | Go, Gin                      |
| Microservices  | Go, gRPC                     |
| AI Service     | Python, Flask                |
| Databases      | PostgreSQL (one per service) |
| Cache          | Redis                        |
| Message Broker | RabbitMQ                     |
| File Storage   | Supabase Storage             |
| Container      | Docker, Docker Compose       |

---

## Service Architecture Diagram

```mermaid
graph TB
    Client(["Browser\n(Svelte 5 — :5173)"])

    subgraph Gateway["API Gateway (:8080)"]
        HTTP["REST / HTTP\n(Gin)"]
        WS["WebSocket Hub\n/ws/chatroom"]
        SSE["SSE\n/sse/timeline\n/sse/notification"]
        MW["Auth Middleware\n(JWT + Redis)"]
    end

    subgraph Services["Backend Microservices (gRPC)"]
        AuthSvc["Auth Service\n(:50052)"]
        UserSvc["User Service\n(:50051)"]
        ThreadSvc["Thread Service\n(:50053)"]
        InteractionSvc["Interaction Service\n(:50054)"]
        MessageSvc["Message Service\n(:50055)"]
        NotifSvc["Notification Service\n(:50056)"]
        AdminSvc["Admin Service\n(:50057)"]
        CommunitySvc["Community Service\n(:50058)"]
        SupabaseSvc["Supabase Service\n(:50059)"]
        MailSvc["Mail Service"]
        AISvc["AI Service\n(:8032) — Python"]
    end

    subgraph DBs["Databases (PostgreSQL)"]
        AuthDB[("auth_service")]
        UserDB[("user_service")]
        ThreadDB[("thread_service")]
        InteractionDB[("interaction_service")]
        MessageDB[("message_service")]
        NotifDB[("notification_service")]
        AdminDB[("admin_service")]
        CommunityDB[("community_service")]
    end

    subgraph Infra["Infrastructure"]
        Redis[("Redis\n(cache / sessions)")]
        MQ["RabbitMQ\n(async events)"]
        Supabase["Supabase\n(file storage)"]
    end

    %% Client <-> Gateway
    Client -- "REST" --> HTTP
    Client -- "WebSocket" --> WS
    Client -- "SSE" --> SSE
    HTTP --> MW

    %% Gateway -> Services (gRPC)
    MW -- "gRPC" --> AuthSvc
    MW -- "gRPC" --> UserSvc
    MW -- "gRPC" --> ThreadSvc
    MW -- "gRPC" --> InteractionSvc
    MW -- "gRPC" --> MessageSvc
    MW -- "gRPC" --> NotifSvc
    MW -- "gRPC" --> AdminSvc
    MW -- "gRPC" --> CommunitySvc
    WS -- "gRPC" --> MessageSvc

    %% Auth calls User during login
    AuthSvc -- "gRPC (JWT info)" --> UserSvc

    %% Services -> own DB
    AuthSvc --- AuthDB
    UserSvc --- UserDB
    ThreadSvc --- ThreadDB
    InteractionSvc --- InteractionDB
    MessageSvc --- MessageDB
    NotifSvc --- NotifDB
    AdminSvc --- AdminDB
    CommunitySvc --- CommunityDB

    %% Services -> Redis
    AuthSvc -- "tokens / sessions" --> Redis
    InteractionSvc -- "counts" --> Redis
    Gateway -- "session check" --> Redis

    %% Services -> Supabase (via SupabaseSvc)
    AuthSvc -- "gRPC" --> SupabaseSvc
    UserSvc -- "gRPC" --> SupabaseSvc
    ThreadSvc -- "gRPC" --> SupabaseSvc
    MessageSvc -- "gRPC" --> SupabaseSvc
    SupabaseSvc -- "HTTP" --> Supabase

    %% RabbitMQ event bus
    AuthSvc -- "publish: user_registered" --> MQ
    InteractionSvc -- "publish: thread_liked" --> MQ
    AdminSvc -- "publish: premium_approved" --> MQ
    MQ -- "consume" --> MailSvc
    MQ -- "consume" --> NotifSvc
```

---

## Services Overview

### API Gateway

**Port:** `8080` | **Framework:** Gin

Single entry point for all client requests. Validates JWT tokens via Redis, then proxies calls to the appropriate microservice over gRPC. Also hosts the WebSocket hub for real-time chat and Server-Sent Events (SSE) for timeline and notification pushes.

Key responsibilities:

- JWT authentication middleware
- Admin-only route authorization
- gRPC client pool to all backend services
- WebSocket hub (`/ws/chatroom`)
- SSE streams (`/sse/timeline`, `/sse/notification`)
- Swagger docs at `/swagger/`

---

### Auth Service

**Port:** `50052` (gRPC) | **DB:** `auth_service`

Handles all credential management and identity workflows.

| Method                    | Description                                                            |
| ------------------------- | ---------------------------------------------------------------------- |
| `Register`                | Creates credentials, hashes password, stores security questions        |
| `Login`                   | Validates credentials, calls User service for profile, issues JWT pair |
| `Logout` / `Refresh`      | Token lifecycle management via Redis                                   |
| `CreateOTP` / `VerifyOTP` | One-time passwords for sensitive actions                               |
| `VerifyRecaptcha`         | Google reCAPTCHA validation                                            |
| `ChangePassword`          | Reset via security question + answer                                   |
| `BanUser` / `UnbanUser`   | Admin actions                                                          |

On successful registration, publishes a `user_registration` event to RabbitMQ so the Mail service can send a confirmation email.

---

### User Service

**Port:** `50051` (gRPC) | **DB:** `user_service`

Manages user profiles and the social graph.

| Method                                 | Description                          |
| -------------------------------------- | ------------------------------------ |
| `CreateUser` / `UpdateUser`            | Profile CRUD                         |
| `GetProfile` / `GetMiniProfile`        | Profile retrieval with follow status |
| `SearchUserProfile`                    | Full-text user search                |
| `FollowUser` / `UnfollowUser`          | Follow graph management              |
| `GetTopFollowerAccount`                | Leaderboard / recommendations        |
| `UpdatePremiumStatus`                  | Toggled by Admin service on approval |
| `GetUserPrivate` / `UpdateUserPrivate` | Privacy settings                     |

---

### Thread Service

**Port:** `50053` (gRPC) | **DB:** `thread_service`

Core content service — threads are the tweet-equivalent posts.

| Method                                                                   | Description                    |
| ------------------------------------------------------------------------ | ------------------------------ |
| `CreateThread` / `DeleteThread`                                          | Post lifecycle                 |
| `GetGlobalThread` / `GetFollowingThread`                                 | Feed queries                   |
| `GetThreadDetails`                                                       | Single thread with reply chain |
| `GetUserThreads` / `GetUserMedia`                                        | Profile tab data               |
| `GetTopTags` / `GetTagRelatedThread`                                     | Hashtag browsing               |
| `SearchRelatedThread`                                                    | Full-text search               |
| `PinThread` / `UnpinThread`                                              | Profile pinning                |
| `CreateThreadCategory` / `UpdateThreadCategory` / `DeleteThreadCategory` | Admin-managed categories       |

---

### Interaction Service

**Port:** `50054` (gRPC) | **DB:** `interaction_service` | **Cache:** Redis

Tracks all engagement actions. Counts are cached in Redis for performance.

| Method                                   | Description                                       |
| ---------------------------------------- | ------------------------------------------------- |
| `LikeThread` / `UnlikeThread`            | Like management                                   |
| `BookmarkThread` / `UnbookmarkThread`    | Bookmark management                               |
| `RepostThread` / `UnrepostThread`        | Repost management                                 |
| `GetThreadStats`                         | Combined likes + reposts + bookmarks for a thread |
| `GetLikedThreads` / `GetRepostedThreads` | User activity tabs                                |

On like, publishes a `thread_liked` event to RabbitMQ, which the Notification service consumes to create a notification.

---

### Message Service

**Port:** `50055` (gRPC) | **DB:** `message_service`

Manages private and group direct messaging.

| Method                                            | Description        |
| ------------------------------------------------- | ------------------ |
| `CreatePrivateChatroom` / `CreateChatroom`        | Room creation      |
| `GetChatroomByUser` / `SearchChatroom`            | Room listing       |
| `CreateChat` / `DeleteChat` / `GetChatByChatroom` | Message CRUD       |
| `AddParticipant` / `RemoveParticipant`            | Group management   |
| `DeleteChatHistory` / `UpdateChatHistory`         | History management |

Real-time delivery is handled by the Gateway's WebSocket hub, which calls this service to persist messages.

---

### Notification Service

**Port:** `50056` (gRPC) | **DB:** `notification_service` | **Consumer:** RabbitMQ

Event-driven — most notifications are created by consuming RabbitMQ events (likes, follows, community updates, mentions).

| Method                                                    | Description                 |
| --------------------------------------------------------- | --------------------------- |
| `GetUserNotifications`                                    | Paginated notification list |
| `GetNotificationPreference` / `SetNotificationPreference` | Per-type opt-in/out         |

---

### Admin Service

**Port:** `50057` (gRPC) | **DB:** `admin_service`

Back-office operations only accessible to admin-role users.

| Method                                                                        | Description                            |
| ----------------------------------------------------------------------------- | -------------------------------------- |
| `GetPremiumRequests` / `ApprovePremiumRequest` / `RejectPremiumRequest`       | Premium upgrades                       |
| `GetUserReports` / `ApproveUserReport` / `RejectUserReport`                   | Moderation                             |
| `GetCommunityRequests` / `ApproveCommunityRequest` / `RejectCommunityRequest` | Community approvals                    |
| `SendNewsletter`                                                              | Bulk email via RabbitMQ → Mail service |

---

### Community Service

**Port:** `50058` (gRPC) | **DB:** `community_service`

Manages user communities (groups/forums).

| Method                                                                            | Description               |
| --------------------------------------------------------------------------------- | ------------------------- |
| `GetCommunities` / `GetCommunityById`                                             | Listing and detail        |
| `CreateCommunity`                                                                 | Community creation        |
| `CreateCommunityCategory` / `UpdateCommunityCategory` / `DeleteCommunityCategory` | Admin category management |

---

### Supabase Service

**Port:** `50059` (gRPC)

Thin wrapper around the Supabase Storage HTTP API. Other services call this via gRPC instead of touching external storage directly.

| Method        | Description                                         |
| ------------- | --------------------------------------------------- |
| `UploadImage` | Upload bytes to Supabase bucket, returns public URL |
| `DeleteImage` | Remove file from bucket                             |

---

### Mail Service

**No HTTP/gRPC port exposed.** Runs as a RabbitMQ consumer.

Listens for events on relevant exchanges and dispatches transactional emails (registration confirmations, newsletters, notification emails).

---

### AI Service

**Port:** `8032` | **Language:** Python

Provides ML-based recommendations and content analysis. Called directly by the Gateway.

---

## API Routes

Base URL: `http://localhost:8080/api/v1`

### Auth

| Method | Path                   | Auth  | Description                  |
| ------ | ---------------------- | ----- | ---------------------------- |
| POST   | `/auth/register`       | No    | Register new account         |
| POST   | `/auth/login`          | No    | Login                        |
| GET    | `/auth/refresh`        | No    | Refresh access token         |
| GET    | `/auth/me`             | Yes   | Current user info            |
| POST   | `/auth/logout`         | Yes   | Logout                       |
| POST   | `/auth/deactivate`     | Yes   | Deactivate account           |
| POST   | `/auth/otp`            | No    | Request OTP                  |
| POST   | `/auth/otp/verify`     | No    | Verify OTP                   |
| POST   | `/auth/recaptcha`      | No    | Verify reCAPTCHA             |
| POST   | `/auth/email`          | No    | Check email existence        |
| GET    | `/auth/question`       | No    | Get security questions       |
| POST   | `/auth/user-question`  | No    | Get user's security question |
| POST   | `/auth/answer`         | No    | Verify security answer       |
| POST   | `/auth/password/reset` | No    | Reset password               |
| POST   | `/auth/ban`            | Admin | Ban user                     |
| POST   | `/auth/unban`          | Admin | Unban user                   |
| GET    | `/auth/credentials`    | Admin | List all credentials         |

### Users

| Method | Path                 | Auth | Description               |
| ------ | -------------------- | ---- | ------------------------- |
| GET    | `/user/mini-profile` | Yes  | Current user mini profile |
| GET    | `/profile/:id`       | Yes  | User profile              |
| PUT    | `/profile/:id`       | Yes  | Update profile            |
| GET    | `/user/top-followed` | Yes  | Top followed accounts     |
| GET    | `/profile/search`    | Yes  | Search users              |
| POST   | `/user/:id/follow`   | Yes  | Follow user               |
| DELETE | `/user/:id/follow`   | Yes  | Unfollow user             |
| GET    | `/user/private`      | Yes  | Get privacy settings      |
| PUT    | `/user/private`      | Yes  | Update privacy settings   |

### Threads

| Method | Path                         | Auth  | Description            |
| ------ | ---------------------------- | ----- | ---------------------- |
| GET    | `/thread/category`           | Yes   | List thread categories |
| POST   | `/thread`                    | Yes   | Create thread          |
| GET    | `/thread`                    | Yes   | Global feed            |
| GET    | `/thread/following`          | Yes   | Following feed         |
| GET    | `/thread/:id`                | Yes   | Thread detail          |
| DELETE | `/thread/:id`                | Yes   | Delete thread          |
| GET    | `/thread/user/:userId`       | Yes   | User's threads         |
| GET    | `/thread/liked-by/:userId`   | Yes   | User's liked threads   |
| GET    | `/thread/replied-by/:userId` | Yes   | User's replies         |
| GET    | `/thread/user-media/:userId` | Yes   | User's media           |
| GET    | `/thread/tags/:tag`          | Yes   | Threads by hashtag     |
| GET    | `/thread/search`             | Yes   | Search threads         |
| GET    | `/thread/bookmarks`          | Yes   | User's bookmarks       |
| POST   | `/thread/:id/like`           | Yes   | Like thread            |
| DELETE | `/thread/:id/like`           | Yes   | Unlike thread          |
| POST   | `/thread/:id/bookmark`       | Yes   | Bookmark thread        |
| DELETE | `/thread/:id/bookmark`       | Yes   | Remove bookmark        |
| POST   | `/thread/:id/repost`         | Yes   | Repost thread          |
| DELETE | `/thread/:id/repost`         | Yes   | Remove repost          |
| POST   | `/thread/:id/pin`            | Yes   | Pin thread             |
| DELETE | `/thread/:id/pin`            | Yes   | Unpin thread           |
| GET    | `/tags/top`                  | Yes   | Trending hashtags      |
| POST   | `/thread/category`           | Admin | Create category        |
| PUT    | `/thread/category/:id`       | Admin | Update category        |
| DELETE | `/thread/category/:id`       | Admin | Delete category        |

### Messages

| Method | Path                | Auth | Description             |
| ------ | ------------------- | ---- | ----------------------- |
| POST   | `/message/private`  | Yes  | Create private chatroom |
| POST   | `/message/group`    | Yes  | Create group chatroom   |
| GET    | `/message`          | Yes  | List user's chatrooms   |
| GET    | `/message/search`   | Yes  | Search chatrooms        |
| POST   | `/message/:id/chat` | Yes  | Send message            |
| DELETE | `/message/:id/chat` | Yes  | Delete message          |
| GET    | `/message/:id/chat` | Yes  | Get chatroom messages   |

### Notifications

| Method | Path                    | Auth | Description        |
| ------ | ----------------------- | ---- | ------------------ |
| GET    | `/notification/:userId` | Yes  | User notifications |
| GET    | `/notif/preference`     | Yes  | Get preferences    |
| PUT    | `/notif/preference`     | Yes  | Update preferences |

### Communities

| Method | Path                      | Auth  | Description      |
| ------ | ------------------------- | ----- | ---------------- |
| GET    | `/community/category`     | Yes   | List categories  |
| GET    | `/community`              | Yes   | List communities |
| GET    | `/community/:id`          | Yes   | Community detail |
| POST   | `/community`              | Yes   | Create community |
| POST   | `/community/category`     | Admin | Create category  |
| PUT    | `/community/category/:id` | Admin | Update category  |
| DELETE | `/community/category/:id` | Admin | Delete category  |

### Admin

| Method | Path                         | Auth  | Description             |
| ------ | ---------------------------- | ----- | ----------------------- |
| GET    | `/admin/premium`             | Admin | List premium requests   |
| POST   | `/admin/premium`             | Admin | Create premium request  |
| PUT    | `/admin/premium/:id/approve` | Admin | Approve premium request |
| PUT    | `/admin/premium/:id/reject`  | Admin | Reject premium request  |
| GET    | `/admin/report`              | Admin | List user reports       |
| POST   | `/admin/report`              | Admin | Create report           |
| PUT    | `/admin/report/:id/approve`  | Admin | Approve report          |
| PUT    | `/admin/report/:id/reject`   | Admin | Reject report           |
| POST   | `/admin/newsletter`          | Admin | Send newsletter         |

### Real-time

| Type      | Path                | Description               |
| --------- | ------------------- | ------------------------- |
| SSE       | `/sse/timeline`     | Timeline push updates     |
| SSE       | `/sse/notification` | Notification push updates |
| WebSocket | `/ws/chatroom`      | Real-time chat            |

---

## Frontend

**Framework:** Svelte 5 + TypeScript | **Port:** `5173`

### Pages

| Route                         | Page            | Description         |
| ----------------------------- | --------------- | ------------------- |
| `/`                           | Landing         | Public landing page |
| `/auth/login`                 | Login           | Login form          |
| `/auth/register`              | Register        | Registration form   |
| `/auth/reset-password`        | ForgotPassword  | Password recovery   |
| `/home`                       | Home            | Main timeline feed  |
| `/:username/status/:threadId` | ThreadDetail    | Single thread view  |
| `/profile/:userId`            | Profile         | User profile        |
| `/notification/:userId`       | Notification    | Notifications       |
| `/bookmark`                   | Bookmark        | Saved bookmarks     |
| `/message`                    | Messages        | Chat list           |
| `/message/:chatroomId`        | Messages        | Open chatroom       |
| `/explore`                    | Explore         | Explore / trending  |
| `/explore/tags/:tag`          | TagsExplore     | Threads by hashtag  |
| `/explore/search`             | SearchExplore   | Search results      |
| `/premium`                    | Premium         | Premium features    |
| `/community`                  | Community       | Community list      |
| `/community/:id`              | CommunityDetail | Community detail    |
| `/settings`                   | Settings        | Account settings    |
| `/admin`                      | Admin           | Admin dashboard     |

### Key Architecture Decisions

- **Auth state** is managed via a Svelte store (`authStore`) and injected into every Axios request as a `Bearer` token.
- **Route guards** (`isAuth`, `isUnauth`, `isAdmin`) redirect users based on authentication and role.
- **SSE connections** are opened on the Home and Notification pages for real-time updates without polling.
- **WebSocket** is opened once when the Messages page mounts and persists for the session.

---

## Infrastructure

### Docker Services

| Service              | Image               | Port         |
| -------------------- | ------------------- | ------------ |
| postgres             | postgres            | 5432         |
| redis                | redis               | 6379         |
| rabbitmq             | rabbitmq:management | 5672 / 15672 |
| gateway              | local build         | 8080         |
| auth-service         | local build         | 50052        |
| user-service         | local build         | 50051        |
| thread-service       | local build         | 50053        |
| interaction-service  | local build         | 50054        |
| message-service      | local build         | 50055        |
| notification-service | local build         | 50056        |
| admin-service        | local build         | 50057        |
| community-service    | local build         | 50058        |
| supabase-service     | local build         | 50059        |
| mail-service         | local build         | —            |
| ai-service           | local build         | 8032         |
| frontend             | local build         | 5173         |

### Databases

Each service owns its own PostgreSQL database (database-per-service pattern):

| Database               | Owner Service        |
| ---------------------- | -------------------- |
| `auth_service`         | Auth Service         |
| `user_service`         | User Service         |
| `thread_service`       | Thread Service       |
| `interaction_service`  | Interaction Service  |
| `message_service`      | Message Service      |
| `notification_service` | Notification Service |
| `admin_service`        | Admin Service        |
| `community_service`    | Community Service    |

All databases are created on startup via `init.sql`. Each service runs its own migrations with `-migrate` and optionally seeds with `-seed`.

---

## Getting Started

```bash
# Start all services
docker compose up --build

# Access points
# Frontend:    http://localhost:5173
# API Gateway: http://localhost:8080
# Swagger UI:  http://localhost:8080/swagger/index.html
# RabbitMQ UI: http://localhost:15672
```

To run a service with fresh migrations and seed data:

```bash
# Example: auth service
go run main.go -fresh
```
