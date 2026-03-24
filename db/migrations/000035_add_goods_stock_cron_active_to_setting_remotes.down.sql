DO $$
BEGIN
    IF EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name='setting_remotes' 
        AND column_name='goods_stock_cron_active'
    ) THEN
        ALTER TABLE setting_remotes DROP COLUMN goods_stock_cron_active;
    END IF;
END $$;

