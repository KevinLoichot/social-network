```
real-time-forum/
├── cmd/
│   └── server/
│       └── main.go                     # Point d'entrée : InitDB + Router + ListenAndServe
│
├── docker/
│   ├── docker-compose.yml
│   ├── Dockerfile
│   └── Makefile
│
├── migrations/                         # Définition structurelle de la BdD (SQLite)
│   ├── 001_create_tables.sql           # users, sessions, categories, posts, comments, reactions, post_categories
│   ├── 002_seed.sql                    # Données initiales
│   ├── 003_indexes.sql                 # Index de performances
│   ├── 004_update_users_add_messages.sql # first_name, last_name, age, gender + table messages
│   └── 005_add_messages_read.sql       # ALTER TABLE messages ADD COLUMN read BOOLEAN NOT NULL DEFAULT 0
│
├── internal/                           # BACKEND GO
│   │
│   ├── config/
│   │   └── initdb.go                   # Connexion SQLite + RunMigrations
│   │
│   ├── domain/                         # Entités (structs + interfaces)
│   │   ├── category_type.go
│   │   ├── comment_type.go
│   │   ├── message_type.go             # Message, ConversationSummary, MessageRepository, MessageService
│   │   ├── post_type.go
│   │   ├── reaction_type.go
│   │   ├── session_type.go
│   │   └── user_type.go                # User (ID, Username, Password, Email, Error) — pas de champ Token
│   │
│   ├── middleware/
│   │   └── auth.go                     # RequireAuth(next), InjectUser(next)
│   │
│   ├── repositories/                   # Accès DB (requêtes SQL)
│   │   ├── runmigrations.go
│   │   ├── category_repository.go
│   │   ├── comment_repository.go
│   │   ├── message_repository.go       # Save, GetConversation, GetConversationSummaries, MarkAsRead
│   │   ├── post_repository.go          # GetAll, Insert, GetByID
│   │   ├── reaction_repository.go      # React, RemoveReaction, GetReactionCounts
│   │   ├── session_repository.go
│   │   └── user_repository.go
│   │
│   ├── services/                       # Logique métier
│   │   ├── auth_service.go             # Register, Login, Logout, Me
│   │   ├── category_service.go
│   │   ├── comment_service.go
│   │   ├── message_service.go          # Send, GetConversation, GetConversationSummaries, MarkConversationAsRead
│   │   ├── post_service.go             # GetAll, Create, GetByID
│   │   ├── reaction_service.go         # React, RemoveReaction, GetCounts
│   │   └── user_service.go             # List, GetByID
│   │
│   ├── api/                            # HTTP handlers + routes JSON REST
│   │   ├── router.go                   # Router(), toutes les routes, hub WS, serveur de fichiers statiques
│   │   ├── auth_handler.go             # Register, Login, Logout, Me
│   │   ├── category_handler.go
│   │   ├── comment_handler.go
│   │   ├── message_handler.go          # HandleMessages, HandleConversations, HandleMarkRead
│   │   ├── post_handler.go             # HandlePosts (GET all / POST create)
│   │   └── reaction_handler.go
│   │
│   └── ws/                             # WebSocket (temps réel)
│       ├── client.go                   # Client struct, readPump (parse JSON → messageService.Send), writePump
│       ├── hub.go                      # Hub, Run (register/unregister/broadcast/direct), SendTo
│       └── upgrader_handler.go         # ServeWS : auth cookie → Client → hub.register
│
├── web/                                # FRONTEND SPA (Vanilla JS)
│   ├── index.html                      # Shell HTML unique
│   │
│   ├── css/
│   │   └── style.css
│   │
│   ├── img/
│   │   └── logoforum.png
│   │
│   └── js/
│       ├── app.js                      # init() : getMe → setCurrentUserId → connectWS → initSidebar → renderRoute
│       ├── router.js                   # registerRoute, navigate, renderRoute, popstate
│       ├── api.js                      # apiFetch wrapper, toutes les fonctions api*()
│       ├── ws.js                       # connectWS, sendMessage, onMessage, disconnectWS, clearNotification
│       │                               # exports : onlineUsers, lastMessageTime, notifications, setCurrentUserId
│       ├── sidebar.js                  # initSidebar, renderSidebar, clearSidebar
│       └── views/
│           ├── chat_view.js            # openChat, loadMessages, prependMessages, handleScroll (scroll infini)
│           ├── home_view.js            # homeView (posts + logout + déconnexion WS)
│           ├── login_view.js           # loginView (login → connectWS → initSidebar)
│           ├── register_view.js
│           └── thread_view.js          # threadView, renderComments
│
├── go.mod
├── go.sum
├── README.md
└── .env                                # SERVER_PORT, FORUM_DB_PATH (non commité)
```

---

## Routes API JSON

```
POST   /api/register                        → public → Register
POST   /api/login                           → public → Login
POST   /api/logout                          → RequireAuth → Logout
GET    /api/me                              → RequireAuth → Me
GET    /api/posts                           → InjectUser → HandlePosts
POST   /api/posts                           → InjectUser → HandlePosts
GET    /api/comments                        → InjectUser → HandleComments
POST   /api/comments                        → InjectUser → HandleComments
GET    /api/categories                      → public → HandleCategories
POST   /api/reactions                       → RequireAuth → HandleReaction
GET    /api/users                           → RequireAuth → liste tous les users
GET    /api/messages?with=ID&offset=N       → RequireAuth → HandleMessages (10 msgs paginés)
GET    /api/messages/conversations          → RequireAuth → HandleConversations (summaries)
POST   /api/messages/read?with=ID           → RequireAuth → HandleMarkRead
/ws                                         → ServeWS (auth cookie requis)
/js/, /img/, /css/                          → fichiers statiques web/
/*                                          → web/index.html (SPA fallback)
```

---

## Architecture en couches

```
domain  →  repository  →  service  →  handler (api/)
```

- **domain** : structs et interfaces, aucune dépendance externe
- **repository** : accès SQLite, implémente les interfaces du domaine
- **service** : logique métier, orchestre les repositories
- **handler** : HTTP, parse les requêtes, appelle les services, retourne du JSON

## Points clés WebSocket / Chat

- `ws.js::currentUserId` = ID de l'utilisateur connecté (filtre auto-notifications)
- `chat_view.js::currentUserId` = ID de l'interlocuteur ouvert
- Messages GET retournés en DESC → `renderMessages` fait `.reverse()` → affichage chronologique
- `prependMessages` : prepend en ordre DESC → résultat final chronologique (plus ancien en haut)
- Hub utilise `map[int64]*Client` → un seul client par userID (double connexion écrase)
- Présence : `user_list` envoyé à la connexion, `user_online`/`user_offline` broadcast aux autres
- Plusieurs panels de chat peuvent être ouverts simultanément (état par panel)
