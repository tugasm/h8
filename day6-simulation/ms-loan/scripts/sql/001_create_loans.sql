-- 001: tabel pinjaman + angsuran milik ms-loan (database h8_loan, terpisah dari h8_policy).
CREATE TABLE IF NOT EXISTS tbl_loans (
    id                  UUID         PRIMARY KEY,
    idempotency_key     VARCHAR(100) NOT NULL,
    policy_no           VARCHAR(30)  NOT NULL,
    holder_name         VARCHAR(100) NOT NULL,
    principal           BIGINT       NOT NULL,
    tenor_months        INT          NOT NULL,
    disbursement_method VARCHAR(10)  NOT NULL,
    status              VARCHAR(20)  NOT NULL,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
    -- invariant 4: satu key = paling banyak satu pengajuan
    CONSTRAINT uq_loans_idempotency_key UNIQUE (idempotency_key),
    CONSTRAINT ck_loans_principal CHECK (principal > 0),
    CONSTRAINT ck_loans_tenor CHECK (tenor_months BETWEEN 3 AND 36)
);

CREATE TABLE IF NOT EXISTS tbl_loan_installments (
    -- invariant 2: tidak ada angsuran tanpa induk pinjaman
    loan_id        UUID   NOT NULL REFERENCES tbl_loans (id),
    installment_no INT    NOT NULL,
    due_date       DATE   NOT NULL,
    principal      BIGINT NOT NULL,
    PRIMARY KEY (loan_id, installment_no),
    CONSTRAINT ck_installments_principal CHECK (principal > 0)
);
