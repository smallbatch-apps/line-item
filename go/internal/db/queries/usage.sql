-- name: PricesForModels :many
SELECT model, tier, applies_above_prompt_tokens, input, output,
       cache_write_5m, cache_write_1h, cache_read, web_search
FROM model_prices
WHERE model = ANY(@models::text[]);

-- name: UpsertEvent :exec
INSERT INTO usage_events (
    org_id, id, user_id, session_id, agent, subagent_id, subagent_type, skill,
    repo, work_item_key, model, speed, inference_geo, occurred_at, output_category,
    input_tokens, output_tokens, cache_write_5m_tokens, cache_write_1h_tokens,
    cache_read_tokens, web_search_requests, web_fetch_requests,
    price_tier, rate_input, rate_output, rate_cache_write_5m, rate_cache_write_1h,
    rate_cache_read, rate_web_search, output_cost, web_search_cost,
    effort, thinking_tokens
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15,
    $16, $17, $18, $19, $20, $21, $22,
    $23, $24, $25, $26, $27, $28, $29, $30, $31,
    $32, $33
)
ON CONFLICT (org_id, id) DO UPDATE SET
    user_id = EXCLUDED.user_id,
    session_id = EXCLUDED.session_id,
    agent = EXCLUDED.agent,
    subagent_id = EXCLUDED.subagent_id,
    subagent_type = EXCLUDED.subagent_type,
    skill = EXCLUDED.skill,
    repo = EXCLUDED.repo,
    work_item_key = EXCLUDED.work_item_key,
    model = EXCLUDED.model,
    speed = EXCLUDED.speed,
    inference_geo = EXCLUDED.inference_geo,
    occurred_at = EXCLUDED.occurred_at,
    output_category = EXCLUDED.output_category,
    input_tokens = EXCLUDED.input_tokens,
    output_tokens = EXCLUDED.output_tokens,
    cache_write_5m_tokens = EXCLUDED.cache_write_5m_tokens,
    cache_write_1h_tokens = EXCLUDED.cache_write_1h_tokens,
    cache_read_tokens = EXCLUDED.cache_read_tokens,
    web_search_requests = EXCLUDED.web_search_requests,
    web_fetch_requests = EXCLUDED.web_fetch_requests,
    price_tier = EXCLUDED.price_tier,
    rate_input = EXCLUDED.rate_input,
    rate_output = EXCLUDED.rate_output,
    rate_cache_write_5m = EXCLUDED.rate_cache_write_5m,
    rate_cache_write_1h = EXCLUDED.rate_cache_write_1h,
    rate_cache_read = EXCLUDED.rate_cache_read,
    rate_web_search = EXCLUDED.rate_web_search,
    output_cost = EXCLUDED.output_cost,
    web_search_cost = EXCLUDED.web_search_cost,
    effort = EXCLUDED.effort,
    thinking_tokens = EXCLUDED.thinking_tokens,
    received_at = now();

-- name: DeleteShares :exec
DELETE FROM usage_shares WHERE org_id = $1 AND event_id = $2;

-- name: InsertShare :exec
INSERT INTO usage_shares (
    org_id, event_id, category, input_tokens, cache_write_5m_tokens,
    cache_write_1h_tokens, cache_read_tokens, cost
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: CostByCategory :many
SELECT category, coalesce(sum(cost), 0)::bigint AS cost FROM (
    SELECT s.category, s.cost FROM usage_shares s WHERE s.org_id = @org_id
    UNION ALL
    SELECT e.output_category, e.output_cost + e.web_search_cost FROM usage_events e WHERE e.org_id = @org_id
) c
GROUP BY category
ORDER BY category;

-- name: WorkItemTotals :one
SELECT count(*)::bigint AS calls,
       count(*) FILTER (WHERE rate_input IS NULL)::bigint AS unpriced_calls,
       min(occurred_at)::timestamptz AS first_seen,
       max(occurred_at)::timestamptz AS last_seen
FROM usage_events
WHERE org_id = @org_id AND work_item_key = ANY(@keys::text[]);

-- name: WorkItemCostByCategory :many
SELECT category, coalesce(sum(cost), 0)::bigint AS cost FROM (
    SELECT s.category, s.cost
    FROM usage_shares s JOIN usage_events e ON e.org_id = s.org_id AND e.id = s.event_id
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
    UNION ALL
    SELECT e.output_category, e.output_cost + e.web_search_cost
    FROM usage_events e
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
) c
GROUP BY category
ORDER BY cost DESC NULLS LAST;

-- name: WorkItemCostByModel :many
SELECT model, coalesce(sum(cost), 0)::bigint AS cost FROM (
    SELECT e.model, s.cost
    FROM usage_shares s JOIN usage_events e ON e.org_id = s.org_id AND e.id = s.event_id
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
    UNION ALL
    SELECT e.model, e.output_cost + e.web_search_cost
    FROM usage_events e
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
) c
GROUP BY model
ORDER BY cost DESC NULLS LAST;

-- name: WorkItemCostByTokenType :one
SELECT coalesce(sum(input_tokens), 0)::bigint AS input_tokens,
       coalesce(sum(cache_write_5m_tokens), 0)::bigint AS cache_write_5m_tokens,
       coalesce(sum(cache_write_1h_tokens), 0)::bigint AS cache_write_1h_tokens,
       coalesce(sum(cache_read_tokens), 0)::bigint AS cache_read_tokens,
       coalesce(sum(output_tokens), 0)::bigint AS output_tokens,
       coalesce(sum(thinking_tokens), 0)::bigint AS thinking_tokens,
       coalesce(sum(web_search_requests), 0)::bigint AS web_search_requests,
       coalesce(sum(input_tokens * rate_input), 0)::bigint AS input_cost,
       coalesce(sum(cache_write_5m_tokens * rate_cache_write_5m), 0)::bigint AS cache_write_5m_cost,
       coalesce(sum(cache_write_1h_tokens * rate_cache_write_1h), 0)::bigint AS cache_write_1h_cost,
       coalesce(sum(cache_read_tokens * rate_cache_read), 0)::bigint AS cache_read_cost,
       coalesce(sum(output_cost), 0)::bigint AS output_cost,
       coalesce(sum(thinking_tokens * rate_output), 0)::bigint AS thinking_cost,
       coalesce(sum(web_search_cost), 0)::bigint AS web_search_cost
FROM usage_events
WHERE org_id = @org_id AND work_item_key = ANY(@keys::text[]);

-- name: WorkItemReach :one
SELECT count(DISTINCT session_id)::bigint AS sessions, count(DISTINCT user_id)::bigint AS people
FROM usage_events
WHERE org_id = @org_id AND work_item_key = ANY(@keys::text[]);

-- name: WorkItemMatrix :many
SELECT category, model, coalesce(sum(cost), 0)::bigint AS cost FROM (
    SELECT s.category, e.model, s.cost
    FROM usage_shares s JOIN usage_events e ON e.org_id = s.org_id AND e.id = s.event_id
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
    UNION ALL
    SELECT e.output_category, e.model, e.output_cost + e.web_search_cost
    FROM usage_events e
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
) c
GROUP BY category, model;

-- name: WorkItemDaily :many
SELECT day::date AS day, category, coalesce(sum(cost), 0)::bigint AS cost FROM (
    SELECT (e.occurred_at AT TIME ZONE 'UTC')::date AS day, s.category, s.cost
    FROM usage_shares s JOIN usage_events e ON e.org_id = s.org_id AND e.id = s.event_id
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
    UNION ALL
    SELECT (e.occurred_at AT TIME ZONE 'UTC')::date, e.output_category, e.output_cost + e.web_search_cost
    FROM usage_events e
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
) c
GROUP BY day, category
ORDER BY day;

-- name: WorkItemPeople :many
SELECT u.id, u.name, u.avatar_url, coalesce(sum(c.cost), 0)::bigint AS cost FROM (
    SELECT e.user_id,
           coalesce(e.output_cost, 0) + coalesce(e.web_search_cost, 0)
             + coalesce((SELECT sum(s.cost) FROM usage_shares s WHERE s.org_id = e.org_id AND s.event_id = e.id), 0) AS cost
    FROM usage_events e
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
) c JOIN users u ON u.id = c.user_id
GROUP BY u.id, u.name, u.avatar_url
ORDER BY cost DESC;

-- name: WorkItemKeyCosts :many
SELECT work_item_key, coalesce(sum(cost), 0)::bigint AS cost FROM (
    SELECT e.work_item_key,
           coalesce(e.output_cost, 0) + coalesce(e.web_search_cost, 0)
             + coalesce((SELECT sum(s.cost) FROM usage_shares s WHERE s.org_id = e.org_id AND s.event_id = e.id), 0) AS cost
    FROM usage_events e
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
) c
GROUP BY work_item_key;

-- Dashboard queries. A key's project is its prefix ("PROJ" in "PROJ-12");
-- unassigned usage has none, so a project filter leaves it out.

-- name: CostsDaily :many
SELECT day::date AS day, category, coalesce(sum(cost), 0)::bigint AS cost FROM (
    SELECT (e.occurred_at AT TIME ZONE 'UTC')::date AS day, s.category, s.cost
    FROM usage_shares s JOIN usage_events e ON e.org_id = s.org_id AND e.id = s.event_id
    WHERE e.org_id = @org_id AND e.occurred_at >= @since
      AND (sqlc.narg('person')::uuid IS NULL OR e.user_id = sqlc.narg('person'))
      AND (sqlc.narg('project')::text IS NULL OR substring(e.work_item_key FROM '^([A-Za-z][A-Za-z0-9_]*)-[0-9]+$') = sqlc.narg('project'))
      AND (sqlc.narg('repo')::text IS NULL OR e.repo = sqlc.narg('repo'))
    UNION ALL
    SELECT (e.occurred_at AT TIME ZONE 'UTC')::date, e.output_category, e.output_cost + e.web_search_cost
    FROM usage_events e
    WHERE e.org_id = @org_id AND e.occurred_at >= @since
      AND (sqlc.narg('person')::uuid IS NULL OR e.user_id = sqlc.narg('person'))
      AND (sqlc.narg('project')::text IS NULL OR substring(e.work_item_key FROM '^([A-Za-z][A-Za-z0-9_]*)-[0-9]+$') = sqlc.narg('project'))
      AND (sqlc.narg('repo')::text IS NULL OR e.repo = sqlc.narg('repo'))
) c
GROUP BY day, category
ORDER BY day;

-- name: CostsByKey :many
SELECT work_item_key, coalesce(sum(cost), 0)::bigint AS cost, array_agg(DISTINCT user_id)::uuid[] AS people FROM (
    SELECT e.work_item_key, e.user_id,
           coalesce(e.output_cost, 0) + coalesce(e.web_search_cost, 0)
             + coalesce((SELECT sum(s.cost) FROM usage_shares s WHERE s.org_id = e.org_id AND s.event_id = e.id), 0) AS cost
    FROM usage_events e
    WHERE e.org_id = @org_id AND e.occurred_at >= @since
      AND (sqlc.narg('person')::uuid IS NULL OR e.user_id = sqlc.narg('person'))
      AND (sqlc.narg('project')::text IS NULL OR substring(e.work_item_key FROM '^([A-Za-z][A-Za-z0-9_]*)-[0-9]+$') = sqlc.narg('project'))
      AND (sqlc.narg('repo')::text IS NULL OR e.repo = sqlc.narg('repo'))
) c
GROUP BY work_item_key;

-- name: CostsPeople :many
SELECT DISTINCT u.id, u.name FROM usage_events e JOIN users u ON u.id = e.user_id
WHERE e.org_id = $1
ORDER BY u.name;

-- name: CostsProjects :many
SELECT DISTINCT p::text AS project FROM (
    SELECT substring(work_item_key FROM '^([A-Za-z][A-Za-z0-9_]*)-[0-9]+$') AS p FROM usage_events WHERE org_id = $1
) k
WHERE p IS NOT NULL
ORDER BY 1;

-- name: CostsRepos :many
SELECT DISTINCT repo FROM usage_events WHERE org_id = $1 ORDER BY 1;

-- name: WorkItemRepos :many
SELECT repo, coalesce(sum(cost), 0)::bigint AS cost FROM (
    SELECT e.repo,
           coalesce(e.output_cost, 0) + coalesce(e.web_search_cost, 0)
             + coalesce((SELECT sum(s.cost) FROM usage_shares s WHERE s.org_id = e.org_id AND s.event_id = e.id), 0) AS cost
    FROM usage_events e
    WHERE e.org_id = @org_id AND e.work_item_key = ANY(@keys::text[])
) c
GROUP BY repo
ORDER BY cost DESC;
