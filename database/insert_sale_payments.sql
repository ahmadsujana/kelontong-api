-- Insert cash payments for all sale transactions that don't have payments yet
INSERT INTO payments (transaction_id, amount, method, notes, created_at)
SELECT 
    t.id,
    t.total_amount,
    'cash',
    'Auto-generated cash payment for sale transaction',
    t.created_at
FROM transactions t
LEFT JOIN payments p ON t.id = p.transaction_id
WHERE t.type = 'sale' AND p.id IS NULL;