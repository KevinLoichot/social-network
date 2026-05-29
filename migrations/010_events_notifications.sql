-- Group events
CREATE TABLE IF NOT EXISTS events (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	group_id    INTEGER NOT NULL,
	creator_id  INTEGER NOT NULL,
	title       TEXT NOT NULL,
	description TEXT,
	event_date  DATETIME NOT NULL,
	created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (group_id)   REFERENCES groups(id)  ON DELETE CASCADE,
	FOREIGN KEY (creator_id) REFERENCES users(id)   ON DELETE CASCADE
);

-- User responses to events (going / not going)
CREATE TABLE IF NOT EXISTS event_responses (
	event_id   INTEGER NOT NULL,
	user_id    INTEGER NOT NULL,
	option     TEXT NOT NULL CHECK(option IN ('going', 'not_going')),
	PRIMARY KEY (event_id, user_id),
	FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
	FOREIGN KEY (user_id)  REFERENCES users(id)  ON DELETE CASCADE
);

-- In-app notifications
CREATE TABLE IF NOT EXISTS notifications (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id    INTEGER NOT NULL,
	type       TEXT NOT NULL CHECK(type IN ('follow_request', 'group_invitation', 'group_join_request', 'group_event')),
	ref_id     INTEGER,
	read       INTEGER NOT NULL DEFAULT 0,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
