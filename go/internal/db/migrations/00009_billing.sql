-- +goose Up

-- A plan is a flat monthly price for a seat band. seat_limit null = unlimited.
CREATE TABLE plans (
    code        text PRIMARY KEY,
    name        text NOT NULL,
    price_cents integer NOT NULL,
    seat_limit  integer
);

INSERT INTO plans (code, name, price_cents, seat_limit) VALUES
    ('small', 'Up to 10 seats', 1495, 10),
    ('unlimited', 'Unlimited seats', 4995, NULL);

-- The product each payment provider sells for a plan.
CREATE TABLE provider_products (
    provider   text NOT NULL,
    plan       text NOT NULL REFERENCES plans (code),
    product_id text NOT NULL,
    PRIMARY KEY (provider, plan),
    UNIQUE (provider, product_id)
);

INSERT INTO provider_products (provider, plan, product_id) VALUES
    ('dodo', 'small', 'pdt_0NtATMw1kPWTXt0OJZeaD'),
    ('dodo', 'unlimited', 'pdt_0NtATbr44YhLpix43e4V7');

-- One per org, created with it. The trial is ours, not the provider's, so it
-- needs no card. The rest mirrors the provider's subscription, normalised.
CREATE TABLE subscriptions (
    org_id          uuid PRIMARY KEY REFERENCES orgs (id) ON DELETE CASCADE,
    trial_ends_at   timestamptz NOT NULL,
    plan            text REFERENCES plans (code),
    status          text NOT NULL DEFAULT 'none'
                    CHECK (status IN ('none', 'active', 'past_due', 'canceled', 'ended')),
    paid_until      timestamptz,
    provider        text NOT NULL DEFAULT '',
    customer_id     text NOT NULL DEFAULT '',
    subscription_id text NOT NULL DEFAULT '',
    updated_at      timestamptz NOT NULL DEFAULT now()
);

INSERT INTO subscriptions (org_id, trial_ends_at)
SELECT id, now() + interval '14 days' FROM orgs;

-- +goose Down

DROP TABLE subscriptions;
DROP TABLE provider_products;
DROP TABLE plans;
