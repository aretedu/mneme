CREATE TABLE subscriptions (
    user_id              uuid PRIMARY KEY,
    plan                 text NOT NULL CHECK (plan IN ('plus', 'pro')),
    period               text NOT NULL CHECK (period IN ('month', 'year')),
    status               text NOT NULL CHECK (status IN ('active', 'past_due', 'ended')),
    period_start         timestamptz NOT NULL,
    period_end           timestamptz NOT NULL,
    cancel_at_period_end boolean NOT NULL,
    next_plan            text NOT NULL CHECK (next_plan IN ('', 'plus', 'pro')),
    next_period          text NOT NULL CHECK (next_period IN ('', 'month', 'year')),
    retries              integer NOT NULL CHECK (retries >= 0),
    next_attempt_at      timestamptz NOT NULL,
    renewing_payment_id  uuid,
    created_at           timestamptz NOT NULL,
    updated_at           timestamptz NOT NULL
);

CREATE INDEX subscriptions_due_idx ON subscriptions (next_attempt_at)
    WHERE status IN ('active', 'past_due') AND renewing_payment_id IS NULL;

CREATE TABLE payment_methods (
    user_id    uuid PRIMARY KEY,
    provider   text NOT NULL,
    token      text NOT NULL,
    label      text NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE TABLE checkouts (
    id           uuid PRIMARY KEY,
    user_id      uuid NOT NULL,
    plan         text NOT NULL CHECK (plan IN ('plus', 'pro')),
    period       text NOT NULL CHECK (period IN ('month', 'year')),
    price        bigint NOT NULL CHECK (price > 0),
    credit       bigint NOT NULL CHECK (credit >= 0),
    amount       bigint NOT NULL CHECK (amount > 0),
    currency     text NOT NULL,
    status       text NOT NULL CHECK (status IN ('open', 'paid', 'failed')),
    provider     text NOT NULL,
    provider_ref text NOT NULL,
    url          text NOT NULL,
    failure      text NOT NULL,
    created_at   timestamptz NOT NULL,
    expires_at   timestamptz NOT NULL,
    completed_at timestamptz
);

CREATE INDEX checkouts_user_idx ON checkouts (user_id, created_at DESC);

CREATE TABLE payments (
    id           uuid PRIMARY KEY,
    user_id      uuid NOT NULL,
    kind         text NOT NULL CHECK (kind IN ('checkout', 'renewal')),
    plan         text NOT NULL CHECK (plan IN ('plus', 'pro')),
    period       text NOT NULL CHECK (period IN ('month', 'year')),
    amount       bigint NOT NULL CHECK (amount > 0),
    currency     text NOT NULL,
    status       text NOT NULL CHECK (status IN ('pending', 'succeeded', 'failed')),
    provider     text NOT NULL,
    provider_ref text NOT NULL,
    failure      text NOT NULL,
    checkout_id  uuid,
    created_at   timestamptz NOT NULL,
    settled_at   timestamptz
);

CREATE INDEX payments_user_idx ON payments (user_id, created_at DESC);
CREATE INDEX payments_pending_idx ON payments (created_at) WHERE status = 'pending';
