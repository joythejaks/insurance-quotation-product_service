-- Create UUID extension if not exists
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create products table
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Seed products
INSERT INTO products (code, name, description) VALUES
('PROD-LIFE-001', 'Term Life Insurance', 'Basic life insurance for a specific term'),
('PROD-PA-001', 'Personal Accident', 'Coverage for accidental death and disability'),
('PROD-HLTH-001', 'Health Shield', 'Comprehensive health insurance plan');