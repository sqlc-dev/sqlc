-- name: IncludedUsageSince :one
SELECT sum(plan_credits) AS credits_usd
FROM TokenMetering
WHERE team_id = {team_id:String} AND user_id = {user_id:String};

-- name: RecordSearchUsage :exec
INSERT INTO TokenMetering (team_id, user_id, plan_credits, request_id, model)
SELECT {team_id:String}, {user_id:String}, {plan_credits:Float64}, {request_id:UUID}, {model:String}
WHERE NOT EXISTS (
    SELECT 1 FROM TokenMetering WHERE request_id = {request_id:UUID}
);
