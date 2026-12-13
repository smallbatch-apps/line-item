-- name: CreateSubscription :exec
INSERT INTO subscriptions (org_id, trial_ends_at) VALUES ($1, $2);

-- name: OrgBilling :one
SELECT s.trial_ends_at, s.plan, s.status, s.paid_until, s.provider, s.customer_id, s.subscription_id,
       p.name AS plan_name, p.price_cents, p.seat_limit,
       (SELECT count(*) FROM org_members m WHERE m.org_id = s.org_id)::int AS seats_used
FROM subscriptions s LEFT JOIN plans p ON p.code = s.plan
WHERE s.org_id = $1;

-- name: MemberSeat :one
-- A member's seat number: their position by join order, counting from 1.
SELECT count(*)::int FROM org_members m, org_members me
WHERE me.org_id = $1 AND me.user_id = $2 AND m.org_id = me.org_id
  AND (m.created_at, m.user_id) <= (me.created_at, me.user_id);

-- name: Plans :many
SELECT * FROM plans ORDER BY price_cents;

-- name: ProductForPlan :one
SELECT product_id FROM provider_products WHERE provider = $1 AND mode = $2 AND plan = $3;

-- name: PlanForProduct :one
SELECT plan FROM provider_products WHERE provider = $1 AND mode = $2 AND product_id = $3;

-- name: SetSubscription :exec
UPDATE subscriptions
SET plan = $2, status = $3, paid_until = $4, provider = $5, customer_id = $6, subscription_id = $7, updated_at = now()
WHERE org_id = $1;

-- name: SetMemberRole :execrows
UPDATE org_members SET role = $3 WHERE org_id = $1 AND user_id = $2;
