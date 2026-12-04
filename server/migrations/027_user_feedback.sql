-- Create user_feedback table
CREATE TABLE IF NOT EXISTS user_feedback (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    subject VARCHAR(100) NOT NULL,
    message VARCHAR(300) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Add index for user_id to speed up lookups if needed
CREATE INDEX IF NOT EXISTS idx_user_feedback_user_id ON user_feedback(user_id);
