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

INSERT INTO browser_profiles (name, profile_directory, active)
SELECT 'CLI Test Browser', './seed-test-profile', 1
WHERE NOT EXISTS (
    SELECT 1 FROM browser_profiles
    WHERE name = 'CLI Test Browser' COLLATE NOCASE AND active = 1
);

INSERT INTO websites
    (name, base_url, login_url, browser_profile_id, description, active)
SELECT 'CLI Test Site', 'http://localhost:4444', NULL, p.id,
       'Local website fixture for testing form field mappings.', 1
FROM browser_profiles p
WHERE p.name = 'CLI Test Browser' COLLATE NOCASE AND p.active = 1
  AND NOT EXISTS (
      SELECT 1 FROM websites WHERE name = 'CLI Test Site' COLLATE NOCASE
  );

INSERT INTO website_forms
    (website_id, entity_id, name, target_url, submit_selector, success_selector,
     confirmation_required, active)
SELECT w.id, e.id, 'CLI Test Contact Form', 'http://localhost:4444',
       'button[type="submit"]', NULL, 1, 1
FROM websites w
CROSS JOIN data_entities e
WHERE w.name = 'CLI Test Site' COLLATE NOCASE
  AND e.table_name = 'data_cli_test_contacts'
  AND NOT EXISTS (
      SELECT 1 FROM website_forms f
      WHERE f.website_id = w.id AND f.name = 'CLI Test Contact Form'
  );

INSERT INTO field_mappings
    (website_form_id, source_field_id, target_selector, selector_type,
     target_type, required, transformation, default_value)
SELECT wf.id, f.id, 'input[name="' || f.name || '"]',
       'css', 'input', f.required, NULL, NULL
FROM websites w
JOIN website_forms wf ON wf.website_id = w.id
JOIN data_entities e ON e.table_name = 'data_cli_test_contacts'
JOIN data_fields f ON f.entity_id = e.id
WHERE w.name = 'CLI Test Site' COLLATE NOCASE
  AND wf.name = 'CLI Test Contact Form'
  AND NOT EXISTS (
      SELECT 1 FROM field_mappings m
      WHERE m.website_form_id = wf.id AND m.source_field_id = f.id
  );

DROP TABLE seed_test_fields;
