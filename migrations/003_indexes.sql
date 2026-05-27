/*
Indexes speed up SELECT queries by letting the database locate rows
without scanning the entire table — similar to an index in a book.
They improve WHERE filters and JOIN performance on frequently queried columns.
*/

-- Indexes for user lookup
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);

-- Indexes on posts
CREATE INDEX idx_posts_user ON posts(user_id);

-- Indexes on comments
CREATE INDEX idx_comments_post ON comments(post_id);
CREATE INDEX idx_comments_user ON comments(user_id);

-- Indexes on reactions
CREATE INDEX idx_reactions_target ON reactions(target_type, target_id);
CREATE INDEX idx_reactions_user ON reactions(user_id);

-- Indexes for date-based sorting and filtering
CREATE INDEX idx_posts_created ON posts(created_at);
CREATE INDEX idx_comments_created ON comments(created_at);
