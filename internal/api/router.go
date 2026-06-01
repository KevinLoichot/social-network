package api

import (
	"social-network/internal/domain"
	"social-network/internal/middleware"
	"social-network/internal/ws"
	"net/http"
	"strings"
)

// Router wires all handlers and middleware, then returns the configured HTTP mux.
func Router(
	userService domain.UserService,
	authService domain.AuthService,
	postService domain.PostService,
	commentService domain.CommentService,
	reactionService domain.ReactionService,
	messageService domain.MessageService,
	followService domain.FollowService,
	groupService domain.GroupService,
	eventService domain.EventService,
	notifService domain.NotificationService,
	groupMessageService domain.GroupMessageService,
) http.Handler {

	mux := http.NewServeMux()

	// Handlers
	authHandler := NewAuthHandler(userService, authService)
	userHandler := NewUserHandler(userService, followService)
	followHandler := NewFollowHandler(followService)
	groupHandler := NewGroupHandler(groupService)
	eventHandler := NewEventHandler(eventService)
	notifHandler := NewNotificationHandler(notifService)
	postHandler := NewPostHandler(postService)
	commentHandler := NewCommentHandler(commentService)
	reactionHandler := NewReactionHandler(reactionService)
	messageHandler := NewMessageHandler(messageService)
	groupMessageHandler := NewGroupMessageHandler(groupMessageService, groupService)
	// Middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Auth routes
	mux.HandleFunc("/api/register", authHandler.Register)
	mux.HandleFunc("/api/login", authHandler.Login)
	mux.HandleFunc("/api/logout", authMiddleware.RequireAuth(authHandler.Logout))
	mux.HandleFunc("/api/me", authMiddleware.RequireAuth(authHandler.Me))
	// Post routes
	mux.HandleFunc("/api/posts", authMiddleware.InjectUser(postHandler.HandlePosts))
	// Comment routes
	mux.HandleFunc("/api/comments", authMiddleware.InjectUser(commentHandler.HandleComments))
	// Reaction routes
	mux.HandleFunc("/api/reactions", authMiddleware.RequireAuth(reactionHandler.HandleReaction))
	// Message routes
	mux.HandleFunc("/api/messages", authMiddleware.RequireAuth(messageHandler.HandleMessages))
	mux.HandleFunc("/api/messages/conversations", authMiddleware.RequireAuth(messageHandler.HandleConversations))
	mux.HandleFunc("/api/messages/read", authMiddleware.RequireAuth(messageHandler.HandleMarkRead))
	// Users routes
	mux.HandleFunc("/api/users/privacy", authMiddleware.RequireAuth(userHandler.PatchPrivacy))
	mux.HandleFunc("/api/users/profile", authMiddleware.InjectUser(userHandler.GetProfile))
	mux.HandleFunc("/api/users/followers", authMiddleware.InjectUser(followHandler.HandleGetFollowers))
	mux.HandleFunc("/api/users/following", authMiddleware.InjectUser(followHandler.HandleGetFollowing))
	// Follow routes
	mux.HandleFunc("/api/follow", authMiddleware.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			followHandler.HandleFollow(w, r)
		case http.MethodDelete:
			followHandler.HandleUnfollow(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	mux.HandleFunc("/api/follow/accept", authMiddleware.RequireAuth(followHandler.HandleAcceptFollow))
	mux.HandleFunc("/api/follow/decline", authMiddleware.RequireAuth(followHandler.HandleDeclineFollow))
	mux.HandleFunc("/api/users", authMiddleware.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		users, err := userService.List()
		if err != nil {
			http.Error(w, "could not fetch users", http.StatusInternalServerError)
			return
		}

		writeJSON(w, users)
	}))

	// Group routes
	mux.HandleFunc("/api/groups", authMiddleware.InjectUser(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if r.URL.Query().Get("id") != "" {
				groupHandler.HandleGetGroup(w, r)
			} else {
				groupHandler.HandleGetGroups(w, r)
			}
		case http.MethodPost:
			groupHandler.HandleCreateGroup(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	mux.HandleFunc("/api/groups/invite", authMiddleware.RequireAuth(groupHandler.HandleInviteMember))
	mux.HandleFunc("/api/groups/join", authMiddleware.RequireAuth(groupHandler.HandleRequestJoin))
	mux.HandleFunc("/api/groups/members/accept", authMiddleware.RequireAuth(groupHandler.HandleAcceptMember))
	mux.HandleFunc("/api/groups/members/decline", authMiddleware.RequireAuth(groupHandler.HandleDeclineMember))
	mux.HandleFunc("/api/groups/messages", authMiddleware.RequireAuth(groupMessageHandler.HandleGetGroupMessages))

	// Event routes
	mux.HandleFunc("/api/events", authMiddleware.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			eventHandler.HandleGetGroupEvents(w, r)
		case http.MethodPost:
			eventHandler.HandleCreateEvent(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	mux.HandleFunc("/api/events/respond", authMiddleware.RequireAuth(eventHandler.HandleRespond))
	// Notification routes
	mux.HandleFunc("/api/notifications", authMiddleware.RequireAuth(notifHandler.HandleGetUnread))
	mux.HandleFunc("/api/notifications/read", authMiddleware.RequireAuth(notifHandler.HandleMarkRead))

	// WebSocket — hub and /ws route
	hub := ws.NewHub()

	go hub.Run()

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWS(hub, authService, messageService, followService, groupService, groupMessageService, w, r)
	})

	// Static files — SPA frontend
	fs := http.FileServer(http.Dir("./web"))

	mux.Handle("/js/", fs)
	mux.Handle("/img/", fs)
	mux.Handle("/css/", fs)

	// Fallback: serve index.html for all non-API routes (SPA client-side routing)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api") {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "./web/index.html")
	})

	return mux
}
