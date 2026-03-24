DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name='report_day' 
        AND column_name='month'
    ) THEN
        ALTER TABLE report_day ADD COLUMN month TEXT;
    END IF;
END $$;