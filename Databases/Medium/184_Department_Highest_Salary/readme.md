# 184. Department Highest Salary

![Difficulty](https://img.shields.io/badge/Difficulty-Medium-orange)
![Language](https://img.shields.io/badge/Language-MySQL-4479A1)
![Topic](https://img.shields.io/badge/Topic-SQL%20%7C%20JOIN%20%7C%20Aggregation-blue)

## Problem

**LeetCode:** [Department Highest Salary](https://leetcode.com/problems/department-highest-salary/)

Given two tables, `Employee` and `Department`, find the employee or employees who earn the highest salary in each department.

The output must contain:

- `Department`: Department name.
- `Employee`: Employee name.
- `Salary`: Employee salary.

**Important:** If multiple employees in the same department share the highest salary, all of them must be included in the result.

## Approach: JOIN + Subquery + MAX()

The solution uses a subquery to calculate the maximum salary for each department, then joins the result back to the `Employee` table to identify the employees earning those salaries.

### Algorithm

1. Query the `Employee` table and group records by `departmentId`.
2. Use `MAX(salary)` to calculate the highest salary in each department.
3. Join the resulting maximum salaries back to the `Employee` table.
4. Match employees using both `departmentId` and `salary`.
5. Join the `Department` table to retrieve department names.
6. Return the department name, employee name, and salary.

## MySQL Solution

```sql
SELECT
    d.name AS Department,
    e.name AS Employee,
    e.salary AS Salary
FROM Employee AS e
JOIN Department AS d
    ON e.departmentId = d.id
JOIN (
    SELECT
        departmentId,
        MAX(salary) AS max_salary
    FROM Employee
    GROUP BY departmentId
) AS highest
    ON e.departmentId = highest.departmentId
    AND e.salary = highest.max_salary;
```

## Example Walkthrough

### Input

**Employee table**

| id | name | salary | departmentId |
|---:|---|---:|---:|
| 1 | Joe | 70000 | 1 |
| 2 | Jim | 90000 | 1 |
| 3 | Henry | 80000 | 2 |
| 4 | Sam | 60000 | 2 |
| 5 | Max | 90000 | 1 |

**Department table**

| id | name |
|---:|---|
| 1 | IT |
| 2 | Sales |

### Step 1: Calculate the maximum salary per department

```sql
SELECT
    departmentId,
    MAX(salary) AS max_salary
FROM Employee
GROUP BY departmentId;
```

Intermediate result:

| departmentId | max_salary |
|---:|---:|
| 1 | 90000 |
| 2 | 80000 |

### Step 2: Match employees with their department's maximum salary

The join condition is:

```sql
ON e.departmentId = highest.departmentId
AND e.salary = highest.max_salary
```

This ensures that only employees earning the highest salary in their respective departments are selected.

### Step 3: Retrieve department names

Join the `Department` table using:

```sql
JOIN Department AS d
    ON e.departmentId = d.id
```

This provides the department names required in the output.

### Expected Output

| Department | Employee | Salary |
|---|---|---:|
| IT | Jim | 90000 |
| Sales | Henry | 80000 |
| IT | Max | 90000 |

Jim and Max both earn the highest salary in the IT department. Both are included because the solution preserves salary ties.

## Alternative Approach: Window Functions

The problem can also be solved using `DENSE_RANK()`.

```sql
WITH RankedEmployees AS (
    SELECT
        d.name AS Department,
        e.name AS Employee,
        e.salary AS Salary,
        DENSE_RANK() OVER (
            PARTITION BY e.departmentId
            ORDER BY e.salary DESC
        ) AS salary_rank
    FROM Employee AS e
    JOIN Department AS d
        ON e.departmentId = d.id
)

SELECT
    Department,
    Employee,
    Salary
FROM RankedEmployees
WHERE salary_rank = 1;
```

### How DENSE_RANK() Works

```sql
DENSE_RANK() OVER (
    PARTITION BY e.departmentId
    ORDER BY e.salary DESC
)
```

- `PARTITION BY departmentId` creates a separate ranking for each department.
- `ORDER BY salary DESC` ranks employees from highest to lowest salary.
- `DENSE_RANK()` assigns rank `1` to the highest salary.
- Employees with equal salaries receive the same rank.

Filtering with `salary_rank = 1` returns every employee with the highest salary in their department.

### Why Not Use LIMIT 1?

Using `LIMIT 1` would return only one employee, potentially excluding other employees who share the highest salary.

The subquery approach and `DENSE_RANK()` correctly preserve all ties.

## Complexity Analysis

Let:

- `n` = number of employees.
- `d` = number of departments.

The exact execution cost depends on the MySQL query optimizer, available indexes, and execution plan.

| Operation | Purpose |
|---|---|
| `GROUP BY` | Groups employees by department |
| `MAX()` | Finds the highest salary per department |
| `JOIN` | Matches employees to their departmental maximum |
| `DENSE_RANK()` | Alternative method for ranking salaries within departments |

The subquery approach requires an intermediate result containing at most one maximum salary per department. Window-function execution may require additional sorting or buffering.

## Key Concepts

- **JOIN:** Combines related records from multiple tables.
- **Subqueries:** Execute an independent query to provide intermediate results.
- **MAX():** Retrieves the highest value within a group.
- **GROUP BY:** Groups records according to a specified column.
- **Window Functions:** Perform calculations across related rows without collapsing individual records.
- **DENSE_RANK():** Assigns rankings while preserving ties.
- **Tie Handling:** Ensures all employees sharing the highest salary are returned.

## Important Takeaways

1. Use `MAX()` with `GROUP BY` to find the highest value within each group.
2. Join aggregate results back to the original table to retrieve the corresponding records.
3. Match using both the grouping column and the aggregate value.
4. Avoid `LIMIT 1` when the problem requires all records tied for the highest value.
5. `DENSE_RANK()` is a useful alternative for ranking records within groups.
6. Choose between grouped subqueries and window functions based on the problem requirements and readability.

## Related Problems

- [LeetCode 178 — Rank Scores](https://leetcode.com/problems/rank-scores/)
- [LeetCode 185 — Department Top Three Salaries](https://leetcode.com/problems/department-top-three-salaries/)
- [LeetCode 585 — Investments in 2016](https://leetcode.com/problems/investments-in-2016/)
- [LeetCode 1045 — Customers Who Bought All Products](https://leetcode.com/problems/customers-who-bought-all-products/)

## Repository Structure

```text
LeetCode-Solutions/
└── Databases/
    └── Medium/
        ├── 184_Department_Highest_Salary.sql
        └── 184_Department_Highest_Salary/
            └── README.md
```

## References

- [LeetCode Problem 184 — Department Highest Salary](https://leetcode.com/problems/department-highest-salary/)
- [MySQL Documentation — Aggregate Functions](https://dev.mysql.com/doc/refman/8.0/en/aggregate-functions.html)
- [MySQL Documentation — Window Functions](https://dev.mysql.com/doc/refman/8.0/en/window-functions.html)
- [MySQL Documentation — JOIN Clause](https://dev.mysql.com/doc/refman/8.0/en/join.html)

---

**Problem:** 184 — Department Highest Salary  
**Difficulty:** Medium  
**Language:** MySQL  
**Topics:** Database, SQL, JOIN, Subqueries, Aggregation, Window Functions

**Author:** [Jeremiah Ogingo](https://github.com/Jeremiahogingo)