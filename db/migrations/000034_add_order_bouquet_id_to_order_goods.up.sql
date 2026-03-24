-- Add order_bouquet_id column if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                   WHERE table_name = 'order_goods' AND column_name = 'order_bouquet_id') THEN
        ALTER TABLE order_goods ADD COLUMN order_bouquet_id integer DEFAULT NULL;
    END IF;
END $$;

-- Add foreign key constraint if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.table_constraints
                   WHERE constraint_name = 'order_goods_order_bouquet_id_fkey') THEN
        ALTER TABLE order_goods
        ADD CONSTRAINT order_goods_order_bouquet_id_fkey
        FOREIGN KEY (order_bouquet_id)
        REFERENCES public.order_bouquets (id)
        MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE SET NULL;
    END IF;
END $$;
