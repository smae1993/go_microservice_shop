CREATE TABLE IF NOT EXISTS products (id TEXT PRIMARY KEY, name TEXT NOT NULL, sku TEXT NOT NULL UNIQUE, unit_price BIGINT NOT NULL CHECK(unit_price>=0), active BOOLEAN NOT NULL);
INSERT INTO products VALUES ('mouse','ماوس بی‌سیم','MOUSE-01',5000000,true),('keyboard','کیبورد مکانیکی','KEY-01',12000000,true),('headphone','هدفون','HEAD-01',8500000,true) ON CONFLICT DO NOTHING;
