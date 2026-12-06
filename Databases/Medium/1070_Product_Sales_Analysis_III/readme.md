# 1070. Product Sales Analysis III

![Difficulty](https://img.shields.io/badge/Difficulty-Medium-orange)
![Language](https://img.shields.io/badge/Language-PostgreSQL-4169E1)
![Topic](https://img.shields.io/badge/Topic-Database%20%7C%20Aggregation-blue)

## Problem

**LeetCode:** [Product Sales Analysis III](https://leetcode.com/problems/product-sales-analysis-iii/)

Given a `Sales` table containing product sales information, find the first year each product was sold and return all sales records belonging to that year.

The required output columns are:

- `product_id`: Product identifier.
- `first_year`: Earliest year the product was sold.
- `quantity`: Quantity sold in that year.
- `price`: Price of the product.

**Important:** A product may have multiple sales records in its first year. Every qualifying record must be returned.

### Sales Table

| Column | Type | Description |
|---|---|---|
| `sale_id` | int | Sales record identifier (primary key) |
| `product_id` | int | Product identifier |
| `year` | int | Sales year |
| `quantity` | int | Quantity sold |
| `price` | int | Product price |

## Approach: MIN() + GROUP BY + JOIN

The solution uses aggregation to identify the earliest sales year for each product, then joins the result back to the original `Sales` table.

This approach separates the problem into two operations:

1. Find the earliest year for every product.
2. Retrieve all sales records matching those product-year combinations.

### Algorithm

1. Create a Common Table Expression (CTE) named `FirstSales`.
2. Group the `Sales` table by `product_id`.
3. Use `MIN(year)` to determine the earliest sales year for each product.
4. Join the CTE back to the original `Sales` table.
5. Match records using both `product_id` and `year`.
6. Select the required output columns.

## PostgreSQL Solution

```sql
WITH FirstSales AS (
    SELECT
        product_id,
        MIN(year) AS first_year
    FROM Sales
    GROUP BY product_id
)

SELECT
    s.product_id,
    f.first_year,
    s.quantity,
    s.price
FROM Sales AS s
JOIN FirstSales AS f
    ON s.product_id = f.product_id
   AND s.year = f.first_year;
```

## Example Walkthrough

### Input: Sales

| sale_id | product_id | year | quantity | price |
|---:|---:|---:|---:|---:|
| 1 | 100 | 2008 | 10 | 5000 |
| 2 | 100 | 2009 | 12 | 5000 |
| 3 | 100 | 2008 | 15 | 5000 |
| 4 | 200 | 2011 | 15 | 9000 |
| 5 | 200 | 2012 | 20 | 9000 |

### Step 1: Identify the First Sales Year

```sql
SELECT
    product_id,
    MIN(year) AS first_year
FROM Sales
GROUP BY product_id;
```

The query groups sales records by product and finds the earliest year for each group.

Intermediate result:

| product_id | first_year |
|---:|---:|
| 100 | 2008 |
| 200 | 2011 |

### Step 2: Join Back to the Sales Table

```sql
JOIN FirstSales AS f
    ON s.product_id = f.product_id
   AND s.year = f.first_year
```

The join retrieves all original sales records whose product and sales year match the earliest year identified in the CTE.

For product `100`, both records from 2008 are retained.

For product `200`, the record from 2011 is retained.

### Step 3: Return the Required Columns

```sql
SELECT
    s.product_id,
    f.first_year,
    s.quantity,
    s.price
```

The final output is:

| product_id | first_year | quantity | price |
|---:|---:|---:|---:|
| 100 | 2008 | 10 | 5000 |
| 100 | 2008 | 15 | 5000 |
| 200 | 2011 | 15 | 9000 |

## Alternative Approach: Window Functions

PostgreSQL supports window functions that can solve the problem without a separate aggregation-and-join step.

Using `RANK()`:

```sql
WITH RankedSales AS (
    SELECT
        product_id,
        year,
        quantity,
        price,
        RANK() OVER (
            PARTITION BY product_id
            ORDER BY year ASC
        ) AS sales_rank
    FROM Sales
)

SELECT
    product_id,
    year AS first_year,
    quantity,
    price
FROM RankedSales
WHERE sales_rank = 1;
```

### How RANK() Works

```sql
RANK() OVER (
    PARTITION BY product_id
    ORDER BY year ASC
)
```

- `PARTITION BY product_id` creates a separate ranking for each product.
- `ORDER BY year ASC` ranks sales records from earliest to latest year.
- `RANK()` assigns rank `1` to every record belonging to the earliest year.
- `WHERE sales_rank = 1` retains all records with the earliest sales year.

### Why Use RANK() Instead of ROW_NUMBER()?

`RANK()` preserves records tied in the earliest year.

For example:

| product_id | year | sales_rank |
|---:|---:|---:|
| 100 | 2008 | 1 |
| 100 | 2008 | 1 |
| 100 | 2009 | 3 |

Using `ROW_NUMBER()` would assign different row numbers to the two 2008 records, selecting only one of them when filtering for row number `1`.

Therefore, `RANK()` is the appropriate window function when all earliest-year records must be returned.

## Understanding the SQL Concepts

### 1. Common Table Expressions (CTEs)

```sql
WITH FirstSales AS (
    SELECT ...
)
```

A CTE defines a named query result that can be referenced by the main SQL statement.

It improves readability by separating the first-year calculation from the final record retrieval.

### 2. MIN()

```sql
MIN(year)
```

Returns the smallest year within each product group.

It is useful when determining the earliest occurrence of a record.

### 3. GROUP BY

```sql
GROUP BY product_id
```

Groups sales records by product so that the earliest year can be calculated independently for each product.

### 4. JOIN

```sql
ON s.product_id = f.product_id
AND s.year = f.first_year
```

Matches each product's earliest sales year with its original sales records.

Using both conditions is essential because matching only by `product_id` would return sales from every year.

### 5. Window Functions

```sql
RANK() OVER (
    PARTITION BY product_id
    ORDER BY year ASC
)
```

Window functions calculate rankings across related rows without collapsing the original records.

They provide an alternative to grouped subqueries when working with ranking and selection problems.

## Complexity Analysis

Let `n` represent the number of records in the `Sales` table.

| Approach | Time Complexity | Explanation |
|---|---|---|
| GROUP BY + JOIN | Typically O(n log n) | Grouping and joining may involve sorting or hashing |
| Window Functions | Typically O(n log n) | Partitioning and ordering may require sorting |

Actual performance depends on the PostgreSQL execution plan, available indexes, and database configuration.

The CTE makes the query easier to understand, but PostgreSQL may inline or otherwise optimize the CTE during execution.

## Key Concepts

- **CTEs:** Organize queries into readable logical sections.
- **MIN():** Finds the earliest or smallest value within a group.
- **GROUP BY:** Groups records based on common column values.
- **JOIN:** Combines aggregated results with original records.
- **Window Functions:** Perform calculations across related records without collapsing rows.
- **RANK():** Assigns rankings while preserving ties.
- **PostgreSQL:** Applies standard SQL aggregation, joins, CTEs, and window-function features.

## Important Takeaways

1. Use `MIN()` with `GROUP BY` to identify the earliest occurrence of each group.
2. Join aggregate results back to the original table when the problem requires additional columns from qualifying records.
3. Match using both the group identifier and the calculated minimum value.
4. Do not use `LIMIT 1` because multiple sales records may exist in the first year.
5. `RANK()` is a useful alternative when multiple rows can share the earliest value.
6. `ROW_NUMBER()` and `RANK()` are not interchangeable when ties must be preserved.
7. CTEs make multi-stage SQL problems easier to organize and maintain.

## Related Problems

- [LeetCode 585 — Investments in 2016](https://leetcode.com/problems/investments-in-2016/)
- [LeetCode 178 — Rank Scores](https://leetcode.com/problems/rank-scores/)
- [LeetCode 184 — Department Highest Salary](https://leetcode.com/problems/department-highest-salary/)
- [LeetCode 185 — Department Top Three Salaries](https://leetcode.com/problems/department-top-three-salaries/)

## Repository Structure

```text
LeetCode-Solutions/
└── Databases/
    └── Medium/
        ├── 1070_Product_Sales_Analysis_III.sql
        └── 1070_Product_Sales_Analysis_III/
            └── README.md
```

## References

- [LeetCode Problem 1070 — Product Sales Analysis III](https://leetcode.com/problems/product-sales-analysis-iii/)
- [PostgreSQL Documentation — Aggregate Functions](https://www.postgresql.org/docs/current/functions-aggregate.html)
- [PostgreSQL Documentation — Window Functions](https://www.postgresql.org/docs/current/tutorial-window.html)
- [PostgreSQL Documentation — WITH Queries](https://www.postgresql.org/docs/current/queries-with.html)
- [PostgreSQL Documentation — Table Expressions and JOINs](https://www.postgresql.org/docs/current/queries-table-expressions.html)

---

**Problem:** 1070 — Product Sales Analysis III  
**Difficulty:** Medium  
**Language:** PostgreSQL  
**Topics:** Database, SQL, Aggregation, CTEs, JOINs, Window Functions

**Author:** [Jeremiah Ogingo](https://github.com/Jeremiahogingo)