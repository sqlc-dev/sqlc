-- name: IncludedUsageSince :one
SELECT sum(TokenMetering.PlanCredits) AS credits_usd
FROM TokenMetering
WHERE TokenMetering.team_id = {team_id:String} AND TokenMetering.user_id = {user_id:String};

-- name: TeamUsage :many
SELECT TokenMetering.* FROM TokenMetering
WHERE TokenMetering.team_id = {team_id:String};

-- name: RecordSearchUsage :exec
INSERT INTO TokenMetering (team_id, user_id, PlanCredits, request_id, model)
SELECT {team_id:String}, {user_id:String}, {PlanCredits:Float64}, {request_id:UUID}, {model:String}
WHERE NOT EXISTS (
    SELECT 1 FROM TokenMetering WHERE TokenMetering.request_id = {request_id:UUID}
);

-- name: UpdateCredit :exec
UPDATE TokenMetering SET PlanCredits = {PlanCredits:Float64}
WHERE TokenMetering.request_id = {request_id:UUID};
