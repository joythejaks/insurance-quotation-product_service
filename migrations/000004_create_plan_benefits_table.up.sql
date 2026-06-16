-- Create plan_benefits junction table
CREATE TABLE plan_benefits (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    plan_id UUID NOT NULL,
    benefit_id UUID NOT NULL,
    coverage_limit DECIMAL(18, 2),
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_plan
        FOREIGN KEY(plan_id)
            REFERENCES plans(id) ON DELETE CASCADE,
    CONSTRAINT fk_benefit
        FOREIGN KEY(benefit_id)
            REFERENCES benefits(id) ON DELETE CASCADE
);

-- Seed plan benefits
-- Linking Life Basic Plan with Natural Death Benefit
INSERT INTO plan_benefits (plan_id, benefit_id, coverage_limit, notes)
SELECT p.id, b.id, 100000000.00, 'Maksimal pertanggungan untuk kematian alami'
FROM plans p, benefits b
WHERE p.code = 'PLAN-LIFE-BASIC' AND b.code = 'BEN-DTH-NAT';

-- Linking Accident Gold Plan with Accidental Death Benefit
INSERT INTO plan_benefits (plan_id, benefit_id, coverage_limit, notes)
SELECT p.id, b.id, 500000000.00, 'Maksimal pertanggungan untuk kecelakaan'
FROM plans p, benefits b
WHERE p.code = 'PLAN-PA-GOLD' AND b.code = 'BEN-DTH-ACC';