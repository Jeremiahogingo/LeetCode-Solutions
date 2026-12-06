-- Write your PostgreSQL query statement below

WITH HighTraffic AS (
    SELECT
        id,
        visit_date,
        people,
        id - ROW_NUMBER() OVER (
            ORDER BY id
        ) AS group_id
    FROM Stadium
    WHERE people >= 100
),

QualifiedGroups AS (
    SELECT
        group_id
    FROM HighTraffic
    GROUP BY group_id
    HAVING COUNT(*) >= 3
)

SELECT
    h.id,
    h.visit_date,
    h.people
FROM HighTraffic AS h
JOIN QualifiedGroups AS q
    ON h.group_id = q.group_id
ORDER BY h.visit_date ASC;
