/*
Migration 004 — Complete user schema + add messages table

Two goals:
1. Add missing columns to the users table (required by the register spec)
2. Create the messages table for private conversations (required for real-time chat)

Note: SQLite ALTER TABLE only supports adding one column per statement.
*/

-- Add missing user fields
ALTER TABLE users ADD COLUMN first_name TEXT;
ALTER TABLE users ADD COLUMN last_name  TEXT;
ALTER TABLE users ADD COLUMN age        INTEGER;
ALTER TABLE users ADD COLUMN gender     TEXT;

-- Table for private messages between users
CREATE TABLE IF NOT EXISTS messages (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	content     TEXT    NOT NULL,
	created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
	sender_id   INTEGER NOT NULL,
	receiver_id INTEGER NOT NULL,
	FOREIGN KEY (sender_id)   REFERENCES users(id),
	FOREIGN KEY (receiver_id) REFERENCES users(id)
);

-- Indexes for fast conversation lookup between two users
CREATE INDEX idx_messages_sender   ON messages(sender_id);
CREATE INDEX idx_messages_receiver ON messages(receiver_id);
