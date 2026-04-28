/*
Seed: populate the database with initial test data (users, posts, comments).
*/

INSERT OR IGNORE INTO users (username, password, email) VALUES
	("alice", "$2a$10$TE2ClmvgHd6p7I.IM.kyNO.MYUy3RNfpzz4R3UDE54yAX1MMufaXS", "alice@example.com"),
	("bob", "$2a$10$HB9ILjInaP/X2P9rHMgWmOBe9joo2I89z87J5IA7FgPhphz7r0fZ.", "bob@example.com");

INSERT OR IGNORE INTO posts (title, content, user_id) VALUES
	("Hello world", "First post on the social network!", 1),
	("Second post", "Another post for testing purposes.", 2);

INSERT OR IGNORE INTO comments (content, post_id, user_id) VALUES
	("Nice post!", 1, 2),
	("Thanks!", 1, 1);
