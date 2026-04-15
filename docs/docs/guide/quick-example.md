# Quick Example

The goal of this page is simple: run your first DPILOT job.

We will build the smallest end-to-end pipeline:

- Read score data from MySQL
- Use a Dify workflow to add `+1` to `score`
- Write the result to PostgreSQL

## Prerequisites

- You have already started DPILOT through [Installation](./getting-started.md)
- You have a working Dify platform
- You have created and published a simple workflow in Dify

That workflow should:

- Accept `score` as input
- Return `score` as output
- Output the input value plus `1`

## Step 1: Configure Dify

Open `http://localhost:3000/configs` and fill in the Dify & DPilot configuration:

- Dify platform URL
- If you plan to execute Dify workflows through the built-in DPILOT engine, also fill in the Dify database settings

![img.png](img.png)

If this example only uses `platform: dify`, the Dify platform URL is enough.

## Step 2: Prepare Source and Sink

Prepare two tables:

- MySQL source table `users.scores`
- PostgreSQL target table `users.scores`

### MySQL Source Table

```sql
CREATE DATABASE IF NOT EXISTS users;

CREATE TABLE users.scores (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    score INT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO users.scores (name, score) VALUES
('Zhang San', 85),
('Li Si', 90),
('Wang Wu', 78);
```

### PostgreSQL Target Table

```sql
CREATE TABLE users.scores (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    score INT NOT NULL
);
```

## Step 3: Write the Smallest Job

Create a `job.yaml`:

```yaml
source:
  type: mysql
  ip: your-mysql-host
  port: 3306
  username: dpilot
  password: dpilot123

sink:
  type: postgres
  ip: your-postgresql-host
  port: 5432
  username: dpilot
  password: dpilot123

transforms:
  - source_table: users.scores
    sink_table: users.scores
    projection: "*, math_add_simple(score) as score"
    incremental_field: id
    incremental_order: ASC
    description: quick_start_demo

workflow_functions:
  - name: math_add_simple
    platform: dify
    appid: your-dify-workflow-appid
```

This means:

- Read `users.scores` from MySQL
- Call `math_add_simple(score)` during synchronization
- Write the processed result to PostgreSQL

## Step 4: Submit and Start the Job

1. Open `http://localhost:3000/`
2. Sign in
3. Go to Job Management
4. Click Create Job
5. Paste or upload `job.yaml`
6. Save the job
7. Start the job manually

Important: a job does not run automatically after creation. You must start it explicitly.

## Step 5: Check Execution Status

Use these two pages:

- **Job Management**: check whether the job is started and whether it is still running
- **Job Tracking**: check total progress, success count, failure count, and partition progress

If execution fails, check these items first:

- Whether the Dify URL is correct
- Whether the Dify workflow has been published
- Whether `appid` is correct
- Whether source and target database connections are reachable

## Step 6: Verify the Result

Query the result in PostgreSQL:

```sql
SELECT * FROM users.scores;
```

If everything works:

- Data has been synchronized from MySQL to PostgreSQL
- The `score` field has been processed by `math_add_simple`, so every row is `1` larger than the original value

## Next Step

- To understand job structure: [Job Configuration File](../user-manual/features/job-structure.md)
- To understand execution behavior: [Job Runtime Principles](../user-manual/features/job-running-principles.md)
- To continue with concepts: [Core Concepts](./core-concepts.md)
