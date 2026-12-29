-- Frame color as #rrggbb, or empty for the default frame.
ALTER TABLE meters ADD COLUMN color text NOT NULL DEFAULT '' CHECK (color ~ '^(#[0-9a-f]{6})?$');
