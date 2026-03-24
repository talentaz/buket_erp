DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name='order_goods' 
        AND column_name='reserved_status'
    ) THEN
        ALTER TABLE order_goods ADD COLUMN reserved_status BOOLEAN DEFAULT false;
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name='order_bouquets' 
        AND column_name='reserved_status'
    ) THEN
        ALTER TABLE order_bouquets ADD COLUMN reserved_status BOOLEAN DEFAULT false;
    END IF;
END $$;