-- Add privacy and image support to posts
ALTER TABLE posts ADD COLUMN privacy    TEXT NOT NULL DEFAULT 'public' CHECK(privacy IN ('public', 'almost_private', 'private'));
ALTER TABLE posts ADD COLUMN image_path TEXT;

-- Add image support to comments
ALTER TABLE comments ADD COLUMN image_path TEXT;

-- Allowed users list for privacy='private' posts
CREATE TABLE IF NOT EXISTS post_allowed_users (
	post_id INTEGER NOT NULL,
	user_id INTEGER NOT NULL,
	PRIMARY KEY (post_id, user_id),
	FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
