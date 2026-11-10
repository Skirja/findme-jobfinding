-- Plans, subscriptions, post purchases, invoices, transactions, free
-- trials, request idempotency, posting entitlements and webhook receipts
-- (ERD §8; slice S5). Money is bigint IDR; organizations and jobs are
-- logical references to the job schema (no cross-schema keys).
--
-- Additions to ERD §8 made in S5 (recorded in the ERD):
--   subscriptions.expiry_reminder_sent_at  the FR-515 reminder was emitted
--                                          (one per subscription);
--   idx_subscriptions_org_active           at most one active subscription
--                                          per organization;
--   free_trials.subscription_id            the subscription row that carries
--                                          the trial's quota and features;
--   idempotency_records.idempotency_key    VARCHAR(255), the contract's
--                                          Idempotency-Key limit;
--   invoice_number_seq                     source of INV-<year>-<n> numbers.

-- +goose Up
CREATE TABLE plans (
    id                   uuid         PRIMARY KEY DEFAULT uuidv7(),
    name                 varchar(50)  NOT NULL,
    slug                 varchar(50)  NOT NULL,
    price_idr            bigint       NOT NULL DEFAULT 0 CHECK (price_idr >= 0),
    duration_days        int          NOT NULL CHECK (duration_days > 0),
    post_limit           int          NOT NULL CHECK (post_limit >= 0),
    is_featured_allowed  boolean      NOT NULL DEFAULT false,
    is_sponsored_allowed boolean      NOT NULL DEFAULT false,
    has_analytics        boolean      NOT NULL DEFAULT false,
    has_talent_pool      boolean      NOT NULL DEFAULT false,
    features             jsonb,
    is_active            boolean      NOT NULL DEFAULT true,
    created_at           timestamptz  NOT NULL DEFAULT now(),
    updated_at           timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_plans_slug ON plans (slug);

-- Reference data (ERD §8.1): unlimited campus-only postings, no payment,
-- never on the public pricing page (FR-517).
INSERT INTO plans (name, slug, price_idr, duration_days, post_limit, has_analytics, features)
VALUES ('Campus Partnership', 'campus-partnership', 0, 365, 0, true,
        '["Unlimited campus-only job posts", "Campus analytics"]'::jsonb);

CREATE TABLE subscriptions (
    id                      uuid        PRIMARY KEY DEFAULT uuidv7(),
    organization_id         uuid        NOT NULL,
    plan_id                 uuid        NOT NULL REFERENCES plans (id),
    status                  varchar(20) NOT NULL DEFAULT 'pending'
                            CHECK (status IN ('pending', 'active', 'suspended', 'expired', 'cancelled')),
    start_date              date,
    end_date                date,
    posts_used              int         NOT NULL DEFAULT 0 CHECK (posts_used >= 0),
    posts_limit             int         NOT NULL CHECK (posts_limit >= 0),
    activated_at            timestamptz,
    expired_at              timestamptz,
    cancelled_at            timestamptz,
    expiry_reminder_sent_at timestamptz,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_subscriptions_org_status ON subscriptions (organization_id, status);
CREATE INDEX idx_subscriptions_end_date ON subscriptions (end_date) WHERE status = 'active';
CREATE UNIQUE INDEX idx_subscriptions_org_active ON subscriptions (organization_id) WHERE status = 'active';

CREATE TABLE post_purchases (
    id               uuid        PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid        NOT NULL,
    quantity         int         NOT NULL CHECK (quantity > 0),
    posts_used       int         NOT NULL DEFAULT 0 CHECK (posts_used >= 0 AND posts_used <= quantity),
    unit_price_idr   bigint      NOT NULL CHECK (unit_price_idr >= 0),
    total_amount_idr bigint      NOT NULL CHECK (total_amount_idr >= 0),
    status           varchar(20) NOT NULL DEFAULT 'pending'
                     CHECK (status IN ('pending', 'active', 'exhausted', 'cancelled', 'refunded')),
    activated_at     timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_post_purchases_org_status ON post_purchases (organization_id, status);

CREATE SEQUENCE invoice_number_seq;

CREATE TABLE invoices (
    id                          uuid         PRIMARY KEY DEFAULT uuidv7(),
    subscription_id             uuid         REFERENCES subscriptions (id),
    post_purchase_id            uuid         REFERENCES post_purchases (id),
    invoice_number              varchar(50)  NOT NULL,
    amount_idr                  bigint       NOT NULL CHECK (amount_idr >= 0),
    currency                    char(3)      NOT NULL DEFAULT 'IDR' CHECK (currency = 'IDR'),
    status                      varchar(20)  NOT NULL DEFAULT 'pending'
                                CHECK (status IN ('pending', 'paid', 'failed', 'void')),
    provider_payment_request_id varchar(255),
    checkout_url                varchar(500),
    due_date                    date,
    paid_at                     timestamptz,
    created_at                  timestamptz  NOT NULL DEFAULT now(),
    updated_at                  timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT chk_invoices_single_source CHECK (num_nonnulls(subscription_id, post_purchase_id) = 1)
);

CREATE UNIQUE INDEX idx_invoices_number ON invoices (invoice_number);
CREATE UNIQUE INDEX idx_invoices_provider_payment_request ON invoices (provider_payment_request_id);
CREATE INDEX idx_invoices_subscription ON invoices (subscription_id);
CREATE INDEX idx_invoices_post_purchase ON invoices (post_purchase_id);

CREATE TABLE transactions (
    id                  uuid         PRIMARY KEY DEFAULT uuidv7(),
    invoice_id          uuid         NOT NULL REFERENCES invoices (id),
    provider_payment_id varchar(255),
    amount_idr          bigint       NOT NULL CHECK (amount_idr >= 0),
    payment_method      varchar(20)  NOT NULL CHECK (payment_method IN ('qris', 'va', 'card', 'ewallet')),
    status              varchar(20)  NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'success', 'failed')),
    provider_response   jsonb,
    processed_at        timestamptz,
    created_at          timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_transactions_provider_payment ON transactions (provider_payment_id);
CREATE INDEX idx_transactions_invoice ON transactions (invoice_id);

CREATE TABLE free_trials (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid        NOT NULL,
    subscription_id uuid        NOT NULL REFERENCES subscriptions (id),
    start_date      date        NOT NULL,
    end_date        date        NOT NULL,
    posts_used      int         NOT NULL DEFAULT 0 CHECK (posts_used >= 0),
    posts_limit     int         NOT NULL CHECK (posts_limit >= 0),
    is_active       boolean     NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    ended_at        timestamptz
);

CREATE UNIQUE INDEX idx_free_trials_org ON free_trials (organization_id);
CREATE UNIQUE INDEX idx_free_trials_subscription ON free_trials (subscription_id);

CREATE TABLE idempotency_records (
    id                      uuid         PRIMARY KEY DEFAULT uuidv7(),
    organization_id         uuid         NOT NULL,
    operation               varchar(80)  NOT NULL,
    idempotency_key         varchar(255) NOT NULL,
    request_hash            char(64)     NOT NULL,
    provider_reference_id   varchar(255),
    provider_attempt_status varchar(24)  NOT NULL DEFAULT 'not_started'
                            CHECK (provider_attempt_status IN ('not_started', 'in_flight', 'reconciling', 'resolved', 'failed')),
    resource_type           varchar(40),
    resource_id             uuid,
    response_status         smallint,
    response_body           jsonb,
    created_at              timestamptz  NOT NULL DEFAULT now(),
    expires_at              timestamptz
);

CREATE UNIQUE INDEX idx_idempotency_records_org_op_key ON idempotency_records (organization_id, operation, idempotency_key);
CREATE UNIQUE INDEX idx_idempotency_records_reference ON idempotency_records (provider_reference_id);
CREATE INDEX idx_idempotency_records_expires ON idempotency_records (expires_at);

CREATE TABLE entitlement_reservations (
    id               uuid         PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid         NOT NULL,
    job_id           uuid         NOT NULL,
    idempotency_key  varchar(255) NOT NULL,
    subscription_id  uuid         REFERENCES subscriptions (id),
    post_purchase_id uuid         REFERENCES post_purchases (id),
    status           varchar(20)  NOT NULL CHECK (status IN ('reserved', 'committed', 'released', 'expired')),
    generation       int          NOT NULL DEFAULT 1 CHECK (generation >= 1),
    reserved_at      timestamptz  NOT NULL,
    committed_at     timestamptz,
    released_at      timestamptz,
    expires_at       timestamptz  NOT NULL,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT chk_entitlement_reservations_single_source CHECK (num_nonnulls(subscription_id, post_purchase_id) = 1)
);

CREATE UNIQUE INDEX idx_entitlement_reservations_key ON entitlement_reservations (idempotency_key);
CREATE UNIQUE INDEX idx_entitlement_reservations_org_job ON entitlement_reservations (organization_id, job_id);
CREATE INDEX idx_entitlement_reservations_expiring ON entitlement_reservations (expires_at) WHERE status = 'reserved';

CREATE TABLE entitlement_reservation_requests (
    id              uuid         PRIMARY KEY DEFAULT uuidv7(),
    reservation_id  uuid         NOT NULL REFERENCES entitlement_reservations (id),
    generation      int          NOT NULL,
    action          varchar(20)  NOT NULL CHECK (action IN ('reserve', 'commit', 'release')),
    idempotency_key varchar(255) NOT NULL,
    request_hash    char(64)     NOT NULL,
    response        jsonb        NOT NULL,
    created_at      timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_entitlement_reservation_requests_key ON entitlement_reservation_requests (idempotency_key);
CREATE UNIQUE INDEX idx_entitlement_reservation_requests_res_gen_action
    ON entitlement_reservation_requests (reservation_id, generation, action);

CREATE TABLE webhook_receipts (
    id             uuid         PRIMARY KEY DEFAULT uuidv7(),
    provider       varchar(30)  NOT NULL,
    webhook_id     varchar(255) NOT NULL,
    event_type     varchar(80)  NOT NULL,
    payload_hash   char(64)     NOT NULL,
    status         varchar(20)  NOT NULL CHECK (status IN ('received', 'processed', 'rejected', 'failed')),
    received_at    timestamptz  NOT NULL DEFAULT now(),
    processed_at   timestamptz,
    failure_reason text
);

CREATE UNIQUE INDEX idx_webhook_receipts_provider_webhook ON webhook_receipts (provider, webhook_id);

-- +goose Down
DROP TABLE webhook_receipts;
DROP TABLE entitlement_reservation_requests;
DROP TABLE entitlement_reservations;
DROP TABLE idempotency_records;
DROP TABLE free_trials;
DROP TABLE transactions;
DROP TABLE invoices;
DROP SEQUENCE invoice_number_seq;
DROP TABLE post_purchases;
DROP TABLE subscriptions;
DROP TABLE plans;
