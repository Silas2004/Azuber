-- Optionaler Name fürs Auto (z. B. "Golf" oder "Familienkutsche").
ALTER TABLE vehicles ADD COLUMN name text NOT NULL DEFAULT '';
