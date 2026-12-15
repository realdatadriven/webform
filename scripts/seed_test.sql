-- Minimal, repeat-safe fixture for testing the SQL import command.
INSERT INTO data_entities (name, singular_name, table_name, description)
SELECT 'CLI Test Contact', 'CLI Test Contact', 'data_cli_test_contacts',
       'Minimal fixture for testing SQL imports.'
WHERE NOT EXISTS (
    SELECT 1 FROM data_entities WHERE table_name = 'data_cli_test_contacts'
);

CREATE TABLE IF NOT EXISTS data_cli_test_contacts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    email TEXT NOT NULL,
    phone TEXT,
    company TEXT
);

CREATE TEMP TABLE seed_test_fields (
    name TEXT PRIMARY KEY,
    label TEXT NOT NULL,
    field_type TEXT NOT NULL,
    required INTEGER NOT NULL,
    position INTEGER NOT NULL
);

INSERT INTO seed_test_fields (name, label, field_type, required, position)
VALUES
    ('first_name', 'First name', 'text', 1, 0),
    ('last_name', 'Last name', 'text', 1, 1),
    ('email', 'Email', 'email', 1, 2),
    ('phone', 'Phone', 'phone', 0, 3),
    ('company', 'Company', 'text', 0, 4);

INSERT INTO data_fields
    (entity_id, name, label, field_type, required, unique_value, position)
SELECT e.id, s.name, s.label, s.field_type, s.required, 0, s.position
FROM data_entities e
CROSS JOIN seed_test_fields s
WHERE e.table_name = 'data_cli_test_contacts'
  AND NOT EXISTS (
      SELECT 1 FROM data_fields f
      WHERE f.entity_id = e.id AND f.name = s.name
  );

INSERT INTO data_cli_test_contacts (first_name, last_name, email, phone, company)
SELECT 'Ada', 'Lovelace', 'ada@example.test', '000-000-0000', 'Example Company'
WHERE NOT EXISTS (
    SELECT 1 FROM data_cli_test_contacts WHERE email = 'ada@example.test'
);

DROP TABLE seed_test_fields;
