```
real-time-forum/
├── cmd/
│   └── server/
│       └── main.go
│
├── docker/
│   ├── docker-compose.yml
│   ├── Dockerfile
│   └── Makefile
│
├── migrations/
│   ├── 001_create_tables.sql
│   ├── 002_seed.sql
│   ├── 003_indexes.sql
│   ├── 004_update_users_add_messages.sql
│   └── 005_add_messages_read.sql
│
├── internal/                   # BACKEND GO
│   ├── config/
│   │   └── initdb.go
│   │
│   ├── domain/
│   │   ├── category_type.go
│   │   ├── comment_type.go
│   │   ├── message_type.go
│   │   ├── post_type.go
│   │   ├── reaction_type.go
│   │   ├── session_type.go
│   │   └── user_type.go
│   │
│   ├── middleware/
│   │   └── auth.go
│   │
│   ├── repositories/
│   │   ├── runmigrations.go
│   │   ├── category_repository.go
│   │   ├── comment_repository.go
│   │   ├── message_repository.go
│   │   ├── post_repository.go
│   │   ├── reaction_repository.go
│   │   ├── session_repository.go
│   │   └── user_repository.go
│   │
│   ├── services/
│   │   ├── auth_service.go
│   │   ├── category_service.go
│   │   ├── comment_service.go
│   │   ├── message_service.go
│   │   ├── post_service.go
│   │   ├── reaction_service.go
│   │   └── user_service.go
│   │
│   ├── api/                    # HTTP + API REST
│   │   ├── router.go
│   │   ├── auth_handler.go
│   │   ├── category_handler.go
│   │   ├── comment_handler.go
│   │   ├── message_handler.go
│   │   ├── post_handler.go
│   │   └── reaction_handler.go
│   │
│   └── ws/                     # WebSockets (temps réel)
│       ├── client.go
│       ├── hub.go
│       └── upgrader_handler.go
│
├── web/                        # FRONTEND SPA
│   ├── index.html
│   │
│   ├── css/
│   │   └── style.css
│   │
│   ├── img/
│   │   └── logoforum.png
│   │
│   └── js/
│       ├── app.js
│       ├── router.js
│       ├── api.js
│       ├── ws.js
│       ├── sidebar.js
│       └── views/
│           ├── chat_view.js
│           ├── home_view.js
│           ├── login_view.js
│           ├── register_view.js
│           └── thread_view.js
│
├── go.mod
└── go.sum
```
