# Timeline - Social Network

Features ordered by audit priority.
Backend (Kevin) and frontend (colleague) progress in parallel on separate branches.

Legend: `[x]` done · `[ ]` to do · `[~]` partial / needs adaptation

---

## Branch: `feat/auth-profile`

### Backend (Kevin)

**Migration — extend `users` table**
- [x] New migration `006_extend_users.sql`:
  - Add `first_name TEXT NOT NULL DEFAULT ''`
  - Add `last_name TEXT NOT NULL DEFAULT ''`
  - Add `date_of_birth DATE NOT NULL DEFAULT ''`
  - Add `avatar TEXT` (nullable — optional field, stores file path)
  - Add `nickname TEXT` (nullable — optional)
  - Add `about_me TEXT` (nullable — optional)
  - Add `is_public INTEGER NOT NULL DEFAULT 1` (1 = public, 0 = private)
  - Note: `username` column already exists (keep it as nickname fallback if needed)

**Domain — update `User` struct**
- [x] Replace `Age int` and `Gender string` with `DateOfBirth string`, `Avatar string`, `Nickname string`, `AboutMe string`, `IsPublic bool`
- [x] Update `UserService.Register` signature accordingly
- [x] Update `UserRepository` interface if needed

**Register — update handler + service**
- [x] Register route exists (`POST /api/register`)
- [x] Accept new fields: `date_of_birth`, `avatar` (file upload), `nickname`, `about_me`
- [x] Handle avatar upload: store file in `./web/img/avatars/`, save path in DB
- [x] Validate required fields: email, password, first_name, last_name, date_of_birth
- [x] Keep optional fields nullable (avatar, nickname, about_me)
- [x] Detect duplicate email (already implemented)
- [x] Detect duplicate username if applicable

**Login**
- [x] Login by email or username (`POST /api/login`)
- [x] Session cookie set (HttpOnly, 24h TTL)
- [x] Wrong password → 401

**Session / Auth middleware**
- [x] `GET /api/me` — returns current user from cookie
- [x] `POST /api/logout` — deletes session, clears cookie
- [x] `RequireAuth` middleware in place
- [x] `/api/me` response: exclude `password`, include all new fields

**Profile routes**
- [x] `GET /api/users/profile?id=:id` — return user info (exclude password), privacy gating (basic info if private + not owner)
  - Note: follower check will be added in `feat/followers`
- [ ] Posts + followers/following counts on profile (depends on `feat/followers`)
- [x] `PATCH /api/users/privacy` — toggle `is_public` (owner only)

---

### Frontend (colleague)

- [ ] Project setup (Vite + React), routing
- [ ] Register form: email, password, first name, last name, DOB + optional (avatar upload, nickname, about me)
- [ ] Login form (email or username + password)
- [ ] Profile page: avatar, bio, posts list, followers/following counts, toggle public/private button
- [ ] Redirect to login if unauthenticated (protected routes)

---

## Branch: `feat/followers`

### Backend (Kevin)

**Migration**
- [x] New migration `007_followers.sql`:
  - Table `follows`: `id`, `follower_id`, `following_id`, `status TEXT CHECK(status IN ('pending','accepted'))`, `created_at`
  - UNIQUE(follower_id, following_id)

**Domain**
- [x] `Follow` struct: `ID`, `FollowerID`, `FollowingID`, `Status`, `CreatedAt`
- [x] `FollowRepository` interface: `Create`, `GetByIDs`, `GetByID`, `UpdateStatus`, `Delete`, `GetFollowers`, `GetFollowing`, `IsFollowing`
- [x] `FollowService` interface: `Follow`, `Unfollow`, `AcceptFollow`, `DeclineFollow`, `GetFollowers`, `GetFollowing`, `IsFollowing`

**Routes**
- [x] `POST /api/follow` — follow a user (auto-accept if public, pending if private)
- [x] `DELETE /api/follow?id=:followId` — unfollow
- [x] `POST /api/follow/accept?id=:followId` — accept a follow request (target user only)
- [x] `POST /api/follow/decline?id=:followId` — decline a follow request (target user only)
- [x] `GET /api/users/followers?id=:userId` — list followers of a user
- [x] `GET /api/users/following?id=:userId` — list users followed by a user

**Profile visibility enforcement**
- [x] `GET /api/users/profile?id=:id` — returns basic info if private and requester is not a follower
- [ ] `GET /api/users/:id/posts` — return posts only if requester is allowed (public profile OR follower)

---

### Frontend (colleague)

- [ ] Follow/unfollow button on profile page
- [ ] Pending state shown when follow request sent to private profile
- [ ] Accept/decline follow requests (in notifications or dedicated section)
- [ ] Followers / following list on profile

---

## Branch: `feat/posts-privacy`

### Backend (Kevin)

**Migration**
- [ ] New migration `008_posts_privacy.sql`:
  - Add `privacy TEXT NOT NULL DEFAULT 'public' CHECK(privacy IN ('public','almost_private','private'))` to `posts`
  - Add `image_path TEXT` to `posts` (nullable)
  - Add `image_path TEXT` to `comments` (nullable)
  - New table `post_allowed_users`: `post_id`, `user_id` (for `privacy='private'` user selection)

**Posts — adapt existing**
- [~] Post handler/service/repository already exist
- [ ] `POST /api/posts` — accept `privacy` field + optional image upload
  - `public`: visible to all
  - `almost_private`: visible to followers only
  - `private`: visible only to a list of selected users (send `allowed_user_ids[]` in request)
- [ ] Store image in `./web/img/posts/`, save path in DB
- [ ] `GET /api/posts` — feed respects privacy rules:
  - public posts: visible to everyone
  - almost_private: visible if requester follows the author
  - private: visible only if requester is in `post_allowed_users`
- [ ] `GET /api/posts/:id` — same visibility check

**Comments — adapt existing**
- [~] Comment handler/service/repository already exist
- [ ] `POST /api/comments` — accept optional image upload, store in `./web/img/comments/`
- [ ] Comments visible only if parent post is visible to requester

**Image upload — shared helper**
- [ ] Write a reusable `saveUploadedFile(r, fieldName, destDir, allowedExt)` helper used by posts, comments, register

---

### Frontend (colleague)

- [ ] Post creation form: title, content, privacy selector (public/almost private/private + user picker), optional image
- [ ] Comment creation with optional image
- [ ] Feed: only show posts the user is allowed to see (backend enforces, frontend just displays)
- [ ] Display post/comment images

---

## Branch: `feat/groups`

### Backend (Kevin)

**Migration**
- [ ] New migration `009_groups.sql`:
  - Table `groups`: `id`, `title TEXT NOT NULL`, `description TEXT`, `creator_id`, `created_at`
  - Table `group_members`: `group_id`, `user_id`, `status TEXT CHECK(status IN ('invited','requested','accepted'))`, `invited_by`, `created_at`
  - UNIQUE(group_id, user_id)

**Domain**
- [ ] `Group` struct, `GroupMember` struct
- [ ] `GroupRepository`: `Create`, `GetByID`, `GetAll`, `GetMembers`, `AddMember`, `UpdateMemberStatus`, `IsMember`
- [ ] `GroupService`: `CreateGroup`, `InviteMember`, `RequestJoin`, `AcceptMember`, `DeclineMember`, `GetGroups`, `GetGroup`

**Routes — groups**
- [ ] `POST /api/groups` — create group (creator auto-joined as accepted)
- [ ] `GET /api/groups` — list all groups (with membership status for current user)
- [ ] `GET /api/groups/:id` — group detail (members, posts) — members only for posts
- [ ] `POST /api/groups/:id/invite` — invite a follower (any accepted member can invite)
- [ ] `POST /api/groups/:id/join` — request to join (creator accepts/declines)
- [ ] `POST /api/groups/:id/members/:userId/accept` — accept join request or invitation (creator for join requests; invited user for invitations)
- [ ] `POST /api/groups/:id/members/:userId/decline` — decline

**Routes — group posts & comments**
- [ ] `POST /api/groups/:id/posts` — create post in group (members only)
- [ ] `GET /api/groups/:id/posts` — list group posts (members only)
- [ ] `POST /api/groups/:id/posts/:postId/comments` — create comment (members only)

---

### Frontend (colleague)

- [ ] Browse all groups section (join button, request button depending on status)
- [ ] Group creation form
- [ ] Group page: members list, posts, comments
- [ ] Invite flow (select from followers)
- [ ] Join request flow

---

## Branch: `feat/events-notifications`

### Backend (Kevin)

**Migration**
- [ ] New migration `010_events_notifications.sql`:
  - Table `events`: `id`, `group_id`, `creator_id`, `title TEXT NOT NULL`, `description TEXT`, `event_date DATETIME NOT NULL`, `created_at`
  - Table `event_responses`: `event_id`, `user_id`, `option TEXT CHECK(option IN ('going','not_going'))`, UNIQUE(event_id, user_id)
  - Table `notifications`: `id`, `user_id`, `type TEXT`, `ref_id INTEGER`, `read INTEGER DEFAULT 0`, `created_at`
    - Types: `follow_request`, `group_invitation`, `group_join_request`, `group_event`

**Domain**
- [ ] `Event` struct, `EventResponse` struct, `Notification` struct
- [ ] Repositories + services for events and notifications

**Routes — events**
- [ ] `POST /api/groups/:id/events` — create event (members only) → triggers `group_event` notification to all group members
- [ ] `GET /api/groups/:id/events` — list events (members only)
- [ ] `POST /api/events/:id/respond` — vote going/not going (members only)

**Routes — notifications**
- [ ] `GET /api/notifications` — list unread notifications for current user
- [ ] `POST /api/notifications/:id/read` — mark notification as read

**Notification triggers (wire into existing routes)**
- [ ] Follow request sent → notify target user (`follow_request`)
- [ ] Group invitation sent → notify invited user (`group_invitation`)
- [ ] Group join request sent → notify group creator (`group_join_request`)
- [ ] Event created in group → notify all group members (`group_event`)

**WebSocket — push notifications in real time**
- [ ] On notification insert → push to target user's WebSocket connection if online

---

### Frontend (colleague)

- [ ] Event creation form inside group page
- [ ] Event display with going/not going vote buttons
- [ ] Notifications bell/icon visible on all pages
- [ ] Notification list: follow requests, group invitations, join requests, new events
- [ ] Clicking a notification navigates to the relevant page

---

## Branch: `feat/chat`

### Backend (Kevin)

**Private chat — adapt existing WebSocket**
- [~] WebSocket hub + message handler already exist
- [ ] Enforce follow condition: to send a private message, at least one of the two users must follow the other
  - Check in WebSocket message handler before broadcasting/saving
  - Return error to sender if condition not met
- [x] Messages saved to DB
- [x] Message history via `GET /api/messages`
- [x] `GET /api/messages/conversations` — list conversations
- [x] Mark messages as read (`POST /api/messages/read`)

**Group chat — extend WebSocket**
- [ ] New migration `011_group_messages.sql`:
  - Table `group_messages`: `id`, `group_id`, `sender_id`, `content TEXT`, `created_at`
- [ ] Handle `type: 'group_message'` in WebSocket messages
- [ ] Broadcast to all connected members of the group
- [ ] Save to `group_messages` table
- [ ] `GET /api/groups/:id/messages` — history of group messages (members only)

**Emoji support**
- [ ] No backend change needed — emojis are unicode, SQLite stores them natively
- [ ] Ensure Content-Type is `application/json; charset=utf-8` on all responses (already should be)

**Stability**
- [ ] WebSocket hub: recover from panics (add `defer recover()` in goroutines)
- [ ] Handle disconnects cleanly (client map cleanup already in hub.go — verify)

---

### Frontend (colleague)

- [ ] Private chat UI: conversation list + message thread, real-time via WebSocket
- [ ] Group chat UI inside group page, real-time
- [ ] Emoji picker or keyboard emoji support
- [ ] Multi-browser test: two sessions, messages arrive in real time

---

## Branch: `feat/docker-polish`

- [ ] `Dockerfile.frontend` (colleague)
- [ ] Test both containers: `docker compose up`, app accessible in browser
- [ ] Manual audit walkthrough against `audit_checklist.md`
- [ ] Bug fixes

**Bonus**
- [ ] Unfollow confirmation pop-up (frontend)
- [ ] Toggle public/private confirmation pop-up (frontend)
- [ ] `002_seed.sql` with realistic data (Kevin)
- [ ] Docker build script (Kevin)
- [ ] OAuth GitHub (Kevin + colleague)
- [ ] Extra notifications beyond required ones

---

## Summary — branch order

| Branch | Depends on |
|---|---|
| `feat/common-base` | — (done ✓) |
| `feat/auth-profile` | common-base |
| `feat/followers` | auth-profile |
| `feat/posts-privacy` | followers (for visibility rules) |
| `feat/groups` | auth-profile |
| `feat/events-notifications` | groups + followers |
| `feat/chat` | followers (for private msg condition) |
| `feat/docker-polish` | all |
