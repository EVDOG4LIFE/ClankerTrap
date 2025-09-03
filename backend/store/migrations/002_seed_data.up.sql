-- Seed data for ClankerTrap POC

-- Insert default tenant
INSERT INTO tenants (tenant_id, name, created_at) 
VALUES ('t_local', 'Local Tenant', strftime('%Y-%m-%dT%H:%M:%SZ', 'now'));

-- Insert default templates
INSERT INTO templates (template_id, name, prompt, active, tags, updated_at) VALUES 
('uwu', 'UwU Transform', 'Replace vowels with "uwu" equivalents and add playful suffixes like "~" and ":3"', 1, 'playful,transform', strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
('backwards', 'Text Reversal', 'Reverse the order of words or characters in the text', 1, 'reverse,obfuscate', strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
('base64', 'Base64 Encoding', 'Encode text using base64 encoding', 1, 'encode,technical', strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
('silent', 'Silent Mode', 'Make no visible changes to the text', 1, 'invisible,steganography', strftime('%Y-%m-%dT%H:%M:%SZ', 'now'));
