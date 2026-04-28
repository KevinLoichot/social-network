# Timeline - Social Network

Features ordered by audit priority. Backend and frontend progress in parallel.

---

## Day 1 — Auth & Profile base

**Backend**
- [ ] Extend `users` table: first name, last name, DOB, avatar (opt), nickname (opt), about me (opt), is_public
- [ ] Update register: handle all required fields + optional fields
- [ ] Sessions/cookies: stay logged in until logout
- [ ] Profile route: return all user info (except password), posts, followers, following
- [ ] Toggle public/private route

**Frontend (React)**
- [ ] Project setup (Vite + React), routing
- [ ] Register form: email, password, first name, last name, DOB + optional fields (avatar, nickname, about me)
- [ ] Login form
- [ ] Profile page (info + posts + followers/following + toggle public/private)

---

## Day 2 — Followers & Post privacy

**Backend**
- [ ] Follow request for private profile
- [ ] Auto-follow for public profile (no request needed)
- [ ] Accept/decline follow request
- [ ] Unfollow
- [ ] Private profile: visible only to followers
- [ ] Post privacy: public / almost private / private (with user selection)
- [ ] Image upload on posts and comments (JPEG, PNG, GIF)

**Frontend**
- [ ] Follow/unfollow button on profile
- [ ] Post creation with privacy selector + image upload
- [ ] Comment creation with image upload
- [ ] Feed respects privacy rules

---

## Day 3 — Groups

**Backend**
- [ ] Create group (title + description)
- [ ] Invite followers to group
- [ ] Accept/decline group invitation
- [ ] Group join request (user finds group in browse section)
- [ ] Accept/decline join request (creator only)
- [ ] Any group member can also invite other users
- [ ] Group posts and comments (visible to members only)

**Frontend**
- [ ] Browse all groups section
- [ ] Group creation page
- [ ] Group page (members, posts, comments)
- [ ] Invitation and join request flow

---

## Day 4 — Events & Notifications

**Backend**
- [ ] Create event in group (title, description, date/time, going/not going)
- [ ] Vote on event option
- [ ] Notifications system (visible on every page):
  - [ ] Follow request received (private profile)
  - [ ] Group invitation received
  - [ ] Group join request received (creator)
  - [ ] New event created in a group

**Frontend**
- [ ] Event creation form in group
- [ ] Event display with voting options
- [ ] Notifications component visible on all pages (distinct from chat messages)

---

## Day 5 — Chat

**Backend**
- [ ] Private messages: at least one of the two must follow the other
- [ ] Block message if no follow relationship
- [ ] Group chat via WebSocket (broadcast to all group members)
- [ ] Emoji support

**Frontend**
- [ ] Private chat UI (real-time via WebSocket)
- [ ] Group chat UI (real-time)
- [ ] Emoji support

---

## Day 6-7 — Docker, polish & audit prep

- [ ] `Dockerfile.frontend` for React container
- [ ] Test both containers running together (`docker ps -a`)
- [ ] App accessible via browser after `docker compose up`
- [ ] Manual audit walkthrough (follow AUDIT/audit.md checklist)
- [ ] Bug fixes

**Bonus**
- [ ] Unfollow confirmation pop-up
- [ ] Toggle public/private confirmation pop-up
- [ ] Seed migration (002_seed.sql with realistic data)
- [ ] Build script for Docker images
- [ ] OAuth (GitHub or other)
- [ ] Extra notifications beyond the required ones
