-- Create plans table
CREATE TABLE plans (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    premium_amount DECIMAL(18, 2) NOT NULL,
    currency_code VARCHAR(3) NOT NULL, -- e.g., 'USD', 'IDR'. Assumed to be validated by application or master service.
    coverage_start_date DATE,
    coverage_end_date DATE,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT fk_product
        FOREIGN KEY(product_id)
            REFERENCES products(id) ON DELETE CASCADE
);

-- Seed plans
INSERT INTO plans (product_id, code, name, description, premium_amount, currency_code) 
SELECT id, 'PLAN-LIFE-BASIC', 'Life Basic', 'Basic life protection', 150000.00, 'IDR' FROM products WHERE code = 'PROD-LIFE-001';

INSERT INTO plans (product_id, code, name, description, premium_amount, currency_code) 
SELECT id, 'PLAN-PA-GOLD', 'Accident Gold', 'Premium accident protection', 250000.00, 'IDR' FROM products WHERE code = 'PROD-PA-001';