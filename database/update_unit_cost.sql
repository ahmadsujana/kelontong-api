-- Update unit_cost in transaction_details based on product cost
UPDATE transaction_details td
JOIN products p ON td.product_id = p.id
SET td.unit_cost = p.cost
WHERE td.unit_cost = 0;