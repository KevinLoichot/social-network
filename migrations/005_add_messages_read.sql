-- Add read flag to messages to track unread status per conversation.
ALTER TABLE messages ADD COLUMN read BOOLEAN NOT NULL DEFAULT 0;
