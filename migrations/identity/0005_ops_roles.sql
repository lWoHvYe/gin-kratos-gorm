-- AC-62/69/71: ops and finance roles for the controlled refund-ops tool.
INSERT INTO roles (code, name)
SELECT 'ops', 'Operations'
WHERE NOT EXISTS (SELECT 1 FROM roles WHERE code = 'ops');
INSERT INTO roles (code, name)
SELECT 'finance', 'Finance'
WHERE NOT EXISTS (SELECT 1 FROM roles WHERE code = 'finance');
