DO $$
BEGIN
    IF EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name='orders' 
        AND column_name='blank'
    ) THEN
        ALTER TABLE orders DROP COLUMN blank;
    END IF;
END $$;