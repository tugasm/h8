-- 002: skema loans disiapkan di sesi 5; implementasi repository-nya di sesi 6.
CREATE TABLE IF NOT EXISTS loans (
    id                  UUID         PRIMARY KEY,
    idempotency_key     VARCHAR(100),
    policy_id           BIGINT       NOT NULL REFERENCES policies (id),
    principal           BIGINT       NOT NULL,
    tenor_months        INT          NOT NULL,
    disbursement_method VARCHAR(30)  NOT NULL,
    status              VARCHAR(20)  NOT NULL,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT uq_loans_idempotency_key UNIQUE (idempotency_key),
    CONSTRAINT ck_loans_principal CHECK (principal > 0),
    CONSTRAINT ck_loans_tenor CHECK (tenor_months > 0),
    CONSTRAINT ck_loans_status CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'DISBURSED'))
);

CREATE INDEX IF NOT EXISTS idx_loans_policy_id ON loans (policy_id);
