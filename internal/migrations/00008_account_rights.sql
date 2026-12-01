-- +goose Up
-- Prevent in-flight provider completions from recreating deleted budget state.
DELETE FROM provider_budget_state b WHERE NOT EXISTS (SELECT 1 FROM account a WHERE a.id=b.account_id);
ALTER TABLE provider_budget_state ADD CONSTRAINT budget_account_fk FOREIGN KEY(account_id) REFERENCES account(id) ON DELETE CASCADE;
-- Retain only anonymous event type/time after account deletion.
ALTER TABLE audit_event ALTER COLUMN account_id DROP NOT NULL;
ALTER TABLE audit_event DROP CONSTRAINT audit_event_account_id_fkey;
ALTER TABLE audit_event ADD CONSTRAINT audit_event_account_id_fkey FOREIGN KEY(account_id) REFERENCES account(id) ON DELETE SET NULL;
-- +goose Down
ALTER TABLE provider_budget_state DROP CONSTRAINT budget_account_fk;
DELETE FROM audit_event WHERE account_id IS NULL;
ALTER TABLE audit_event DROP CONSTRAINT audit_event_account_id_fkey;
ALTER TABLE audit_event ALTER COLUMN account_id SET NOT NULL;
ALTER TABLE audit_event ADD CONSTRAINT audit_event_account_id_fkey FOREIGN KEY(account_id) REFERENCES account(id) ON DELETE CASCADE;
