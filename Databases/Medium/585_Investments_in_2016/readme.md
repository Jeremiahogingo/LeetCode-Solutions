# 585. Investments in 2016

![Difficulty](https://img.shields.io/badge/Difficulty-Medium-orange)
![Language](https://img.shields.io/badge/Language-MySQL-4479A1)
![Topic](https://img.shields.io/badge/Topic-Database%20%7C%20Window%20Functions-blue)

## Problem

**LeetCode:** [Investments in 2016](https://leetcode.com/problems/investments-in-2016/)

You are given an `Insurance` table containing information about insurance policyholders.

| Column | Type | Description |
|---|---|---|
| `pid` | int | Policyholder ID (primary key) |
| `tiv_2015` | float | Total investment value in 2015 |
| `tiv_2016` | float | Total investment value in 2016 |
| `lat` | float | Latitude of the policyholder's location |
| `lon` | float | Longitude of the policyholder's location |

Calculate the sum of `tiv_2016` for policyholders who satisfy both conditions:

1. Their `tiv_2015` value is shared by at least one other policyholder.
2. Their geographical location, represented by the combination of `lat` and `lon`, is unique.

Return the sum rounded to two decimal places.

## Approach: Window Functions with PARTITION BY

The solution uses SQL window functions to calculate two counts while preserving individual policyholder records.

- `COUNT(*) OVER (PARTITION BY tiv_2015)` counts how many policyholders share the same 2015 investment value.
- `COUNT(*) OVER (PARTITION BY lat, lon)` counts how many policyholders share the same geographical location.

The resulting counts are then used to filter qualifying policyholders before calculating the final investment sum.

### Algorithm

1. Create a Common Table Expression (CTE) named `InsuranceStats`.
2. Calculate the frequency of each `tiv_2015` value using a window function.
3. Calculate the frequency of each `(lat, lon)` coordinate pair using another window function.
4. Select records where:
   - `tiv_2015_count > 1`
   - `location_count = 1`
5. Sum the qualifying `tiv_2016` values.
6. Round the final result to two decimal places.

## MySQL Solution

```sql
WITH InsuranceStats AS (
    SELECT
        tiv_2016,
        COUNT(*) OVER (
            PARTITION BY tiv_2015
        ) AS tiv_2015_count,
        COUNT(*) OVER (
            PARTITION BY lat, lon
        ) AS location_count
    FROM Insurance
)

SELECT
    ROUND(SUM(tiv_2016), 2) AS tiv_2016
FROM InsuranceStats
WHERE tiv_2015_count > 1
  AND location_count = 1;
```

## Example Walkthrough

**Input:**

| pid | tiv_2015 | tiv_2016 | lat | lon |
|---:|---:|---:|---:|---:|
| 1 | 10 | 5 | 10 | 10 |
| 2 | 20 | 20 | 20 | 20 |
| 3 | 10 | 30 | 20 | 20 |
| 4 | 10 | 40 | 40 | 40 |

### Step 1: Identify repeated investment values

The value `10` appears three times, belonging to policyholders `1`, `3`, and `4`.

The value `20` appears only once.

Therefore:

| pid | tiv_2015 | tiv_2015_count |
|---:|---:|---:|
| 1 | 10 | 3 |
| 2 | 20 | 1 |
| 3 | 10 | 3 |
| 4 | 10 | 3 |

### Step 2: Identify unique locations

Policyholders `2` and `3` share the same coordinates `(20, 20)`.

The locations `(10, 10)` and `(40, 40)` each appear once.

| pid | lat | lon | location_count |
|---:|---:|---:|---:|
| 1 | 10 | 10 | 1 |
| 2 | 20 | 20 | 2 |
| 3 | 20 | 20 | 2 |
| 4 | 40 | 40 | 1 |

### Step 3: Apply both conditions

A policyholder must have a repeated `tiv_2015` value and a unique location.

| pid | tiv_2015_count | location_count | Qualifies? |
|---:|---:|---:|---|
| 1 | 3 | 1 | Yes |
| 2 | 1 | 2 | No |
| 3 | 3 | 2 | No |
| 4 | 3 | 1 | Yes |

Only policyholders `1` and `4` qualify.

### Step 4: Calculate the final sum

\[
5 + 40 = 45
\]

**Output:**

| tiv_2016 |
|---:|
| 45.00 |

## Understanding the SQL Concepts

### 1. Common Table Expressions (CTEs)

```sql
WITH InsuranceStats AS (
    SELECT ...
    FROM Insurance
)
```

A CTE creates a named temporary result that can be referenced by the main query.

It helps separate the calculation of intermediate statistics from the final filtering and aggregation.

### 2. Window Functions

```sql
COUNT(*) OVER (
    PARTITION BY tiv_2015
)
```

A window function calculates an aggregate across related rows without collapsing them into a single row.

Unlike `GROUP BY`, it preserves the original individual records.

### 3. Multiple-Column PARTITION BY

```sql
COUNT(*) OVER (
    PARTITION BY lat, lon
)
```

Partitioning by both `lat` and `lon` treats the coordinate pair as one geographical location.

A count of `1` indicates that the location is unique.

### 4. Filtering with Multiple Conditions

```sql
WHERE tiv_2015_count > 1
  AND location_count = 1
```

The `AND` operator ensures that a policyholder must satisfy both requirements.

### 5. Aggregation and Rounding

```sql
ROUND(SUM(tiv_2016), 2)
```

- `SUM()` calculates the total investment value of qualifying policyholders.
- `ROUND(..., 2)` rounds the final result to two decimal places.

## Alternative Approach: GROUP BY and HAVING

The same problem can be solved using subqueries, `GROUP BY`, and `HAVING`.

```sql
SELECT
    ROUND(SUM(tiv_2016), 2) AS tiv_2016
FROM Insurance
WHERE tiv_2015 IN (
    SELECT tiv_2015
    FROM Insurance
    GROUP BY tiv_2015
    HAVING COUNT(*) > 1
)
AND (lat, lon) IN (
    SELECT lat, lon
    FROM Insurance
    GROUP BY lat, lon
    HAVING COUNT(*) = 1
);
```

### How the Alternative Works

**Repeated investment values:**

```sql
SELECT tiv_2015
FROM Insurance
GROUP BY tiv_2015
HAVING COUNT(*) > 1
```

Returns investment values shared by multiple policyholders.

**Unique locations:**

```sql
SELECT lat, lon
FROM Insurance
GROUP BY lat, lon
HAVING COUNT(*) = 1
```

Returns coordinate pairs belonging to exactly one policyholder.

**Filtering:**

The outer query retains records whose `tiv_2015` value and coordinate pair appear in the respective subquery results.

This approach demonstrates how aggregate filtering can be achieved without window functions.

## Complexity Analysis

Let `n` represent the number of records in the `Insurance` table.

| Complexity | Cost | Explanation |
|---|---|---|
| Time | Typically O(n log n) | Window partition processing may involve sorting or indexing |
| Space | Up to O(n) | Intermediate processing may require sorting and partition buffers |

Actual performance depends on the MySQL execution plan, available indexes, and database configuration.

## Key Concepts

- **Common Table Expressions:** Organize complex queries into reusable logical sections.
- **Window Functions:** Perform calculations across related rows without collapsing individual records.
- **PARTITION BY:** Divide rows into groups for window calculations.
- **GROUP BY:** Group records based on shared values.
- **HAVING:** Filter groups using aggregate conditions.
- **Composite Keys:** Treat multiple columns together as a unique identifier.
- **Aggregation:** Calculate totals using `SUM()`.
- **Rounding:** Format numerical results to a specified decimal precision.

## Important Takeaways

1. Window functions preserve individual records while calculating grouped statistics.
2. `PARTITION BY` can operate on multiple columns, making it useful for checking composite values such as geographical coordinates.
3. `COUNT(*) OVER (...)` is useful when you need group counts but still need access to individual rows.
4. `GROUP BY` and `HAVING` provide an alternative for filtering based on aggregate conditions.
5. Both conditions must be satisfied before including a policyholder's investment in the final sum.
6. Apply `ROUND()` to the final aggregate when the required output specifies decimal precision.

## Related Problems

- [LeetCode 1045 — Customers Who Bought All Products](https://leetcode.com/problems/customers-who-bought-all-products/)
- [LeetCode 1193 — Monthly Transactions I](https://leetcode.com/problems/monthly-transactions-i/)
- [LeetCode 1141 — User Activity for the Past 30 Days I](https://leetcode.com/problems/user-activity-for-the-past-30-days-i/)
- [LeetCode 178 — Rank Scores](https://leetcode.com/problems/rank-scores/)

## Repository Structure

```text
LeetCode-Solutions/
└── Databases/
    └── Medium/
        ├── 585_Investments_in_2016.sql
        └── 585_Investments_in_2016/
            └── README.md
```

## References

- [LeetCode Problem 585 — Investments in 2016](https://leetcode.com/problems/investments-in-2016/)
- [MySQL Documentation — Window Functions](https://dev.mysql.com/doc/refman/8.0/en/window-functions.html)
- [MySQL Documentation — WITH (CTEs)](https://dev.mysql.com/doc/refman/8.0/en/with.html)
- [MySQL Documentation — Aggregate Functions](https://dev.mysql.com/doc/refman/8.0/en/aggregate-functions.html)

---

**Problem:** 585 — Investments in 2016  
**Difficulty:** Medium  
**Language:** MySQL  
**Topics:** Database, SQL, Window Functions, Aggregation

**Author:** [Jeremiah Ogingo](https://github.com/Jeremiahogingo)