BEGIN;
ALTER TABLE fee_payments
    DROP COLUMN IF EXISTS provider_id,
    DROP COLUMN IF EXISTS provider_transaction_id,
    DROP COLUMN IF EXISTS currency,
    DROP COLUMN IF EXISTS payment_channel;
DROP TABLE IF EXISTS payment_webhook_events;
DROP TABLE IF EXISTS payment_attempts;
DROP TABLE IF EXISTS institution_payment_configs;
COMMIT;
