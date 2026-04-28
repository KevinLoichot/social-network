```
social-network/
├── cmd/
│   └── server/
│       └── main.go                     # Entry point: InitDB + Router + ListenAndServe
│
├── docker/
│   ├── docker-compose.yml              # Two containers: backend (Go) + frontend (React)
│   ├── Dockerfile                      # Backend container
│   └── Makefile
│
├── migrations/                         # SQLite database schema
│   ├── 001_create_tables.sql           # users, sessions, posts, comments, reactions, messages
│   ├── 002_seed.sql                    # Initial data
│   ├── 003_indexes.sql                 # Performance indexes
│   ├── 004_update_users_add_messages.sql
│   └── 005_add_messages_read.sql
│
├── internal/                           # GO BACKEND
│   │
│   ├── config/
│   │   └── initdb.go                   # SQLite connection + RunMigrations
│   │
│   ├── domain/                         # Entities (structs + interfaces)
│   │   ├── comment_type.go
│   │   ├── message_type.go             # Message, ConversationSummary, MessageRepository, MessageService
│   │   ├── post_type.go
│   │   ├── reaction_type.go
│   │   ├── session_type.go
│   │   └── user_type.go
│   │
│   ├── middleware/
│   │   └── auth.go                     # RequireAuth(next), InjectUser(next)
│   │
│   ├── repositories/                   # DB access (SQL queries)
│   │   ├── runmigrations.go
│   │   ├── comment_repository.go
│   │   ├── message_repository.go       # Save, GetConversation, GetConversationSummaries, MarkAsRead
│   │   ├── post_repository.go          # GetAll, GetByID, GetByUserID, GetLikedByUser, Insert
│   │   ├── reaction_repository.go      # React, RemoveReaction, GetReactionCounts
│   │   ├── session_repository.go
│   │   └── user_repository.go
│   │
│   ├── services/                       # Business logic
│   │   ├── auth_service.go             # Register, Login, Logout, Me
│   │   ├── comment_service.go
│   │   ├── message_service.go          # Send, GetConversation, GetConversationSummaries, MarkConversationAsRead
│   │   ├── post_service.go             # GetAll, Create, GetByID, GetMyPosts, GetMyLikedPosts
│   │   ├── reaction_service.go         # React, RemoveReaction, CountByTargets
│   │   └── user_service.go             # List, GetByID
│   │
│   ├── api/                            # HTTP handlers + JSON REST routes
│   │   ├── router.go                   # Router(), all routes, WS hub, static file server
│   │   ├── auth_handler.go             # Register, Login, Logout, Me
│   │   ├── comment_handler.go
│   │   ├── message_handler.go          # HandleMessages, HandleConversations, HandleMarkRead
│   │   ├── post_handler.go             # HandlePosts (GET all / GET by id / POST create)
│   │   └── reaction_handler.go
│   │
│   └── ws/                             # WebSocket (real-time)
│       ├── client.go                   # Client struct, readPump, writePump
│       ├── hub.go                      # Hub, Run (register/unregister/broadcast/direct), SendTo
│       └── upgrader_handler.go         # ServeWS: auth cookie → Client → hub.register
│
├── web/                                # FRONTEND (React — served by a separate container)
│
├── go.mod
├── go.sum
├── README.md
└── .env                                # SERVER_PORT, SN_DB_PATH (not committed)
```

---

## JSON API Routes

```
POST   /api/register                        → public → Register
POST   /api/login                           → public → Login
POST   /api/logout                          → RequireAuth → Logout
GET    /api/me                              → RequireAuth → Me
GET    /api/posts                           → InjectUser → HandlePosts
POST   /api/posts                           → InjectUser → HandlePosts
GET    /api/comments                        → InjectUser → HandleComments
POST   /api/comments                        → InjectUser → HandleComments
POST   /api/reactions                       → RequireAuth → HandleReaction
GET    /api/users                           → RequireAuth → list all users
GET    /api/messages?with=ID&offset=N       → RequireAuth → HandleMessages (paginated 10)
GET    /api/messages/conversations          → RequireAuth → HandleConversations (summaries)
POST   /api/messages/read?with=ID           → RequireAuth → HandleMarkRead
/ws                                         → ServeWS (auth cookie required)
```

---

## Layered Architecture

```
domain  →  repository  →  service  →  handler (api/)
```

- **domain** : structs and interfaces, no external dependencies
- **repository** : SQLite access, implements domain interfaces
- **service** : business logic, orchestrates repositories
- **handler** : HTTP, parses requests, calls services, returns JSON

## WebSocket / Chat Key Points

- Hub uses `map[int64]*Client` → one client per userID (double connection overwrites)
- Presence: `user_list` sent on connect, `user_online`/`user_offline` broadcast to others
- Direct messages routed to specific client via `direct` channel
- Group chat: broadcast to all group members
