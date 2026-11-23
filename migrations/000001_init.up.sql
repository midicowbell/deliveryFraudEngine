CREATE TABLE IF NOT EXISTS orders (
    id VARCHAR(64) PRIMARY KEY,
    user_phone VARCHAR(16) NOT NULL,
    card_token VARCHAR(64) NOT NULL,
    device_fingerprint VARCHAR(64) NOT NULL,
    building_hash VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS evaluations (
    id BIGSERIAL PRIMARY KEY,
    order_id VARCHAR(64) NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    verdict VARCHAR(16) NOT NULL,
    risk_score INT NOT NULL,
    rule_results JSONB NOT NULL DEFAULT '{}'::jsonb,
    evaluated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
); 
CREATE INDEX IF NOT EXISTS idx_orders_user_phone_created 
    ON orders (user_phone, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_orders_card_token_created 
    ON orders (card_token, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_orders_device_created 
    ON orders (device_fingerprint, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_orders_building_created 
    ON orders (building_hash, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_evaluations_order_id 
    ON evaluations (order_id);