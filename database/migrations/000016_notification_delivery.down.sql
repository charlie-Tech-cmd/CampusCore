BEGIN;
DROP TABLE IF EXISTS notification_deliveries;
DROP TABLE IF EXISTS notification_templates;
DROP TABLE IF EXISTS notification_channel_configs;
ALTER TABLE notifications
    DROP CONSTRAINT IF EXISTS notifications_institution_id_key;
COMMIT;
