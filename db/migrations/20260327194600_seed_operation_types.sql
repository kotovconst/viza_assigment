-- Seed operation types
INSERT INTO operation_types (operation_type_id, description) VALUES
    (1, 'COMPRA A VISTA'),
    (2, 'COMPRA PARCELADA'),
    (3, 'SAQUE'),
    (4, 'PAGAMENTO')
ON CONFLICT (operation_type_id) DO NOTHING;