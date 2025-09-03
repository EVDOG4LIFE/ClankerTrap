-- Remove seed data

DELETE FROM templates WHERE template_id IN ('uwu', 'backwards', 'base64', 'silent');
DELETE FROM tenants WHERE tenant_id = 't_local';
