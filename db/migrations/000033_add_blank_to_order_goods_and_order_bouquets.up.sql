DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name='order_goods' 
        AND column_name='blank'
    ) THEN
        ALTER TABLE order_goods ADD COLUMN blank INTEGER DEFAULT 0;
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name='order_bouquets' 
        AND column_name='blank'
    ) THEN
        ALTER TABLE order_bouquets ADD COLUMN blank INTEGER DEFAULT 0;
    END IF;
END $$;