DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name='bouquet_syncs' 
        AND column_name='search_bouquet_name'
    ) THEN
        ALTER TABLE bouquet_syncs ADD COLUMN search_bouquet_name TEXT;
    END IF;
END $$;