-- 003: data awal. ON CONFLICT membuat seed aman dijalankan ulang.
INSERT INTO policies (policy_no, holder_name, product_name, cash_value, loan_limit, created_by, updated_by)
VALUES
    ('POL-001', 'Budi Santoso', 'Unit Link Prima', 25000000, 20000000, 'seed', 'seed'),
    ('POL-002', 'Siti Aminah',  'Whole Life Plus', 40000000, 32000000, 'seed', 'seed')
ON CONFLICT (policy_no) DO NOTHING;
