CREATE TABLE IF NOT EXISTS groups (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	title       TEXT NOT NULL,
	description TEXT,
	creator_id  INTEGER NOT NULL,
	created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (creator_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS group_members (
	group_id   INTEGER NOT NULL,
	user_id    INTEGER NOT NULL,
	status     TEXT NOT NULL CHECK(status IN ('invited', 'requested', 'accepted')),
	invited_by INTEGER,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	PRIMARY KEY (group_id, user_id),
	FOREIGN KEY (group_id)   REFERENCES groups(id) ON DELETE CASCADE,
	FOREIGN KEY (user_id)    REFERENCES users(id)  ON DELETE CASCADE,
	FOREIGN KEY (invited_by) REFERENCES users(id)  ON DELETE SET NULL
);
