
-- +goose Up

-- =====================================================
-- TERMINALS
-- =====================================================

INSERT INTO terminals (code, city, timezone)
VALUES
    ('BSB', 'Brasília', 'America/Sao_Paulo'),
    ('GYN', 'Goiânia', 'America/Sao_Paulo'),
    ('FOR', 'Fortaleza', 'America/Fortaleza'),
    ('CBA', 'Cuiabá', 'America/Cuiaba'),
    ('PVH', 'Porto Velho', 'America/Porto_Velho'),
    ('MAO', 'Manaus', 'America/Manaus')
ON CONFLICT (code) DO UPDATE SET
    city = EXCLUDED.city,
    timezone = EXCLUDED.timezone;


-- =====================================================
-- GARAGES
-- =====================================================

INSERT INTO garages (code, name)
VALUES
    ('GAR001', 'Garagem Central'),
    ('GAR002', 'Garagem Regional')
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name;


-- =====================================================
-- DRIVERS
-- =====================================================

INSERT INTO drivers (registration, name, garage_id)
SELECT
    seed.registration,
    seed.name,
    garages.id
FROM (
    VALUES
        ('00000001', 'João Silva', 'GAR001'),
        ('00000002', 'Maria Oliveira', 'GAR001'),
        ('00000003', 'Carlos Santos', 'GAR001'),
        ('00000004', 'Ana Souza', 'GAR002'),
        ('00000005', 'Pedro Costa', 'GAR002')
) AS seed(registration, name, garage_code)
JOIN garages ON garages.code = seed.garage_code
ON CONFLICT (registration) DO UPDATE SET
    name = EXCLUDED.name,
    garage_id = EXCLUDED.garage_id;


-- =====================================================
-- VEHICLES
-- =====================================================

INSERT INTO vehicles (prefix, garage_id)
SELECT
    seed.prefix,
    garages.id
FROM (
    VALUES
        ('BUS001', 'GAR001'),
        ('BUS002', 'GAR001'),
        ('BUS003', 'GAR001'),
        ('BUS004', 'GAR002'),
        ('BUS005', 'GAR002')
) AS seed(prefix, garage_code)
JOIN garages ON garages.code = seed.garage_code
ON CONFLICT (prefix) DO UPDATE SET
    garage_id = EXCLUDED.garage_id;


-- +goose Down

DELETE FROM drivers
WHERE registration IN (
    '00000001',
    '00000002',
    '00000003',
    '00000004',
    '00000005'
);

DELETE FROM vehicles
WHERE prefix IN (
    'BUS001',
    'BUS002',
    'BUS003',
    'BUS004',
    'BUS005'
);

DELETE FROM terminals
WHERE code IN ('BSB', 'GYN', 'FOR', 'CBA', 'PVH', 'MAO');

DELETE FROM garages
WHERE code IN ('GAR001', 'GAR002');
