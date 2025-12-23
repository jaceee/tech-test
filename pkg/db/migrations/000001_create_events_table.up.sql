CREATE TABLE IF NOT EXISTS "events" (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(100) NOT NULL,
    description TEXT,
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    -- Optional: Ensure title is not empty and end_time is always after start_time
    CONSTRAINT check_title_not_empty CHECK (length(title) > 0),
    CONSTRAINT check_event_dates CHECK (end_time > start_time)
);
