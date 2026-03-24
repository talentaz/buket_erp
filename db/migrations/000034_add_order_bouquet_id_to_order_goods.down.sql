ALTER TABLE order_goods
DROP CONSTRAINT IF EXISTS order_goods_order_bouquet_id_fkey;

ALTER TABLE order_goods
DROP COLUMN IF EXISTS order_bouquet_id;
