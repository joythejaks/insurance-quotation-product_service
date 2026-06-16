-- Create benefits table
CREATE TABLE benefits (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Seed benefits
INSERT INTO benefits (code, name, description) VALUES
('BEN-DTH-NAT', 'Natural Death Benefit', 'Payout in case of death by natural causes'),
('BEN-DTH-ACC', 'Accidental Death Benefit', 'Payout in case of death by accident'),
('BEN-HOSP-STAY', 'Hospitalization Allowance', 'Daily allowance during hospital stay'),
('BEN-IP-SURG', 'Inpatient Surgery', 'Coverage for surgical procedures during inpatient stay');