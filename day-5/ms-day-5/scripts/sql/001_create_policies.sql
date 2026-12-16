-- 001: tabel policies. Aman dijalankan ulang. Jangan diedit setelah di-push; buat file baru untuk perubahan.
CREATE TABLE IF NOT EXISTS policies (
    id           BIGSERIAL    PRIMARY KEY,
    policy_no    VARCHAR(30)  NOT NULL,
    holder_name  VARCHAR(100) NOT NULL,
    product_name VARCHAR(60)  NOT NULL,
    cash_value   BIGINT       NOT NULL, -- rupiah penuh, bukan FLOAT
    loan_limit   BIGINT       NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by   VARCHAR(50)  NOT NULL,
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by   VARCHAR(50)  NOT NULL,
    CONSTRAINT uq_policies_policy_no UNIQUE (policy_no),
    CONSTRAINT ck_policies_cash_value CHECK (cash_value > 0),
    CONSTRAINT ck_policies_loan_limit CHECK (loan_limit >= 0 AND loan_limit <= cash_value)
);
