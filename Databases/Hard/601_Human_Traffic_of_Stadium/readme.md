# 601. Human Traffic of Stadium

![Difficulty](https://img.shields.io/badge/Difficulty-Hard-red)
![Language](https://img.shields.io/badge/Language-PostgreSQL-4169E1)
![Topic](https://img.shields.io/badge/Topic-SQL%20%7C%20Window%20Functions-blue)
![Technique](https://img.shields.io/badge/Technique-Gaps%20%26%20Islands-purple)

## Problem

**LeetCode:** [Human Traffic of Stadium](https://leetcode.com/problems/human-traffic-of-stadium/)

You are given a `Stadium` table containing information about stadium visits.

| Column | Type | Description |
|---|---|---|
| `id` | int | Unique visit identifier |
| `visit_date` | date | Date of the visit |
| `people` | int | Number of visitors |

Find records belonging to sequences of at least **three consecutive IDs**, where every record in the sequence has at least 100 visitors.

Return all qualifying records, ordered by `visit_date` in ascending order.

**Important:** Consecutive refers to the `id` values, not necessarily consecutive calendar dates.

## Approach: Window Functions + Gaps and Islands

The solution uses `ROW_NUMBER()` to identify consecutive groups of qualifying records.

The central technique is:

\[
group\_id = id - ROW\_NUMBER()
\]

For consecutive IDs, both `id` and `ROW_NUMBER()` increase by one. Their difference therefore remains constant.

When an ID gap occurs, the difference changes, identifying a new group.

### Algorithm

1. Filter the `Stadium` table to retain records where `people >= 100`.
2. Apply `ROW_NUMBER()` over the remaining records, ordered by `id`.
3. Calculate a grouping key using `id - ROW_NUMBER()`.
4. Group records by this calculated key.
5. Use `HAVING COUNT(*) >= 3` to identify groups containing at least three consecutive qualifying records.
6. Join the qualifying group identifiers back to the filtered records.
7. Return all qualifying records ordered by `visit_date`.

## PostgreSQL Solution

```sql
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
```

## Architecture and Query Flow

The solution follows a three-stage SQL processing pipeline.

```text
          Stadium Table
                |
                v
       Filter High Traffic
          people >= 100
                |
                v
       Calculate ROW_NUMBER()
                |
                v
       Generate Group Identifier
       id - ROW_NUMBER()
                |
                v
         Group Consecutive IDs
                |
                v
       Filter Groups (COUNT >= 3)
                |
                v
        Join Qualifying Groups
                |
                v
        Return Matching Records
                |
                v
       ORDER BY visit_date ASC
```

## Example Walkthrough

### Input: Stadium

| id | visit_date | people |
|---:|---|---:|
| 1 | 2017-01-01 | 10 |
| 2 | 2017-01-02 | 109 |
| 3 | 2017-01-03 | 150 |
| 4 | 2017-01-04 | 99 |
| 5 | 2017-01-05 | 145 |
| 6 | 2017-01-06 | 1455 |
| 7 | 2017-01-07 | 199 |
| 8 | 2017-01-09 | 188 |

### Step 1: Filter High-Traffic Records

```sql
WHERE people >= 100
```

Records with fewer than 100 visitors are excluded.

Remaining records:

| id | visit_date | people |
|---:|---|---:|
| 2 | 2017-01-02 | 109 |
| 3 | 2017-01-03 | 150 |
| 5 | 2017-01-05 | 145 |
| 6 | 2017-01-06 | 1455 |
| 7 | 2017-01-07 | 199 |
| 8 | 2017-01-09 | 188 |

### Step 2: Generate Row Numbers and Group Identifiers

```sql
SELECT
    id,
    visit_date,
    people,
    id - ROW_NUMBER() OVER (
        ORDER BY id
    ) AS group_id
FROM Stadium
WHERE people >= 100;
```

Intermediate result:

| id | people | row_number | group_id |
|---:|---:|---:|---:|
| 2 | 109 | 1 | 1 |
| 3 | 150 | 2 | 1 |
| 5 | 145 | 3 | 2 |
| 6 | 1455 | 4 | 2 |
| 7 | 199 | 5 | 2 |
| 8 | 188 | 6 | 2 |

Notice:

- IDs `2, 3` share `group_id = 1`.
- IDs `5, 6, 7, 8` share `group_id = 2`.

The first group contains only two records and does not qualify.

The second group contains four consecutive high-traffic records.

### Step 3: Identify Groups with at Least Three Records

```sql
SELECT
    group_id
FROM HighTraffic
GROUP BY group_id
HAVING COUNT(*) >= 3;
```

Result:

| group_id |
|---:|
| 2 |

### Step 4: Retrieve All Qualifying Records

Join the qualifying group back to `HighTraffic` to retrieve every record belonging to the valid sequence.

### Expected Output

| id | visit_date | people |
|---:|---|---:|
| 5 | 2017-01-05 | 145 |
| 6 | 2017-01-06 | 1455 |
| 7 | 2017-01-07 | 199 |
| 8 | 2017-01-09 | 188 |

All four records qualify because their IDs are consecutive and every record has at least 100 visitors.

Notice that January 8 is missing from the dates. This does not invalidate the sequence because the problem checks consecutive IDs, not dates.

## Understanding the SQL Concepts

### 1. Filtering Records

```sql
WHERE people >= 100
```

Removes records that cannot participate in a valid high-traffic sequence.

Filtering before assigning row numbers is essential because the grouping calculation must operate on the qualifying records.

### 2. ROW_NUMBER()

```sql
ROW_NUMBER() OVER (
    ORDER BY id
)
```

Assigns a sequential number to each filtered record, ordered by its ID.

Example:

| id | row_number |
|---:|---:|
| 2 | 1 |
| 3 | 2 |
| 5 | 3 |
| 6 | 4 |

### 3. Gaps and Islands Technique

```sql
id - ROW_NUMBER() AS group_id
```

This expression identifies consecutive sequences.

For example:

| id | row_number | group_id |
|---:|---:|---:|
| 5 | 1 | 4 |
| 6 | 2 | 4 |
| 7 | 3 | 4 |
| 8 | 4 | 4 |
| 10 | 5 | 5 |
| 11 | 6 | 5 |

IDs `5, 6, 7, 8` belong to one consecutive group, while IDs `10, 11` belong to another.

This technique is commonly called the **Gaps and Islands problem** in SQL.

### 4. GROUP BY and HAVING

```sql
GROUP BY group_id
HAVING COUNT(*) >= 3
```

Groups the records by their calculated identifiers and retains only groups containing at least three records.

Unlike `WHERE`, `HAVING` filters grouped results using aggregate calculations.

### 5. JOIN

```sql
JOIN QualifiedGroups AS q
    ON h.group_id = q.group_id
```

Retrieves all original records belonging to qualifying groups.

This is important because the grouped query only identifies valid group identifiers. The final join retrieves the actual stadium records.

## Alternative Approach: LAG() and LEAD()

Another approach uses `LAG()` and `LEAD()` to inspect neighboring records.

```sql
WITH StadiumNeighbors AS (
    SELECT
        id,
        visit_date,
        people,
        LAG(people, 1) OVER (ORDER BY id) AS prev_1,
        LAG(people, 2) OVER (ORDER BY id) AS prev_2,
        LEAD(people, 1) OVER (ORDER BY id) AS next_1,
        LEAD(people, 2) OVER (ORDER BY id) AS next_2
    FROM Stadium
)

SELECT
    id,
    visit_date,
    people
FROM StadiumNeighbors
WHERE people >= 100
  AND (
      (prev_1 >= 100 AND prev_2 >= 100)
      OR (prev_1 >= 100 AND next_1 >= 100)
      OR (next_1 >= 100 AND next_2 >= 100)
  )
ORDER BY visit_date ASC;
```

### How This Alternative Works

- `LAG()` retrieves values from preceding rows.
- `LEAD()` retrieves values from following rows.
- Each record is checked against its neighboring records.
- A record qualifies when it belongs to at least one sequence of three consecutive IDs satisfying the visitor threshold.

This approach is valid, but the `ROW_NUMBER()` grouping technique is more general and easier to extend to sequences of arbitrary lengths.

## Complexity Analysis

Let `n` represent the number of records in the `Stadium` table.

| Complexity | Cost | Explanation |
|---|---|---|
| Time | Typically O(n log n) | Window-function ordering, grouping, and joining |
| Space | Up to O(n) | Intermediate records and window-function processing |

Actual performance depends on PostgreSQL's execution plan, available indexes, and query optimizer decisions.

## Key Concepts

- **Window Functions:** Perform calculations across related rows without collapsing individual records.
- **ROW_NUMBER():** Assigns sequential numbers to records within an ordered result.
- **Gaps and Islands:** Identifies consecutive sequences in datasets.
- **GROUP BY:** Groups records using a calculated identifier.
- **HAVING:** Filters groups based on aggregate conditions.
- **LAG():** Retrieves values from preceding rows.
- **LEAD():** Retrieves values from following rows.
- **JOIN:** Combines qualifying group identifiers with their original records.
- **CTEs:** Organize multi-stage SQL queries into readable sections.

## Important Takeaways

1. The `id - ROW_NUMBER()` technique is useful for identifying consecutive sequences.
2. Filter records before calculating row numbers when only qualifying records should participate in the sequence.
3. A constant difference between ID and row number identifies a consecutive group.
4. `HAVING COUNT(*) >= 3` identifies groups containing at least three qualifying records.
5. Join qualifying groups back to the original filtered data to retrieve every matching row.
6. Consecutive IDs do not necessarily imply consecutive calendar dates.
7. `LAG()` and `LEAD()` are alternatives for checking neighboring records.
8. The Gaps and Islands technique is useful in event logs, attendance records, transaction histories, and time-series analysis.

## Related Problems

- [LeetCode 180 — Consecutive Numbers](https://leetcode.com/problems/consecutive-numbers/)
- [LeetCode 184 — Department Highest Salary](https://leetcode.com/problems/department-highest-salary/)
- [LeetCode 185 — Department Top Three Salaries](https://leetcode.com/problems/department-top-three-salaries/)
- [LeetCode 1070 — Product Sales Analysis III](https://leetcode.com/problems/product-sales-analysis-iii/)

## Repository Structure

```text
LeetCode-Solutions/
└── Databases/
    └── Hard/
        ├── 601_Human_Traffic_of_Stadium.sql
        └── 601_Human_Traffic_of_Stadium/
            └── README.md
```

## References

- [LeetCode Problem 601 — Human Traffic of Stadium](https://leetcode.com/problems/human-traffic-of-stadium/)
- [PostgreSQL Documentation — Window Functions](https://www.postgresql.org/docs/current/tutorial-window.html)
- [PostgreSQL Documentation — WITH Queries](https://www.postgresql.org/docs/current/queries-with.html)
- [PostgreSQL Documentation — SELECT and GROUP BY](https://www.postgresql.org/docs/current/sql-select.html)

---

**Problem:** 601 — Human Traffic of Stadium  
**Difficulty:** Hard  
**Language:** PostgreSQL  
**Topics:** Database, SQL, Window Functions, CTEs, Gaps and Islands

**Author:** [Jeremiah Ogingo](https://github.com/Jeremiahogingo)