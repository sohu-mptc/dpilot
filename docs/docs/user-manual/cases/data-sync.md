# Cross-Database Sync and Structured Processing

## Scenario Definition

This is the most basic and most common data processing need: read data reliably from one database, perform field mapping, filtering, formatting, or simple transformation, and write the result into another database.

It fits tasks that read from MySQL, PostgreSQL, Doris, and similar systems in batch or continuously, then perform structured processing before writing to a target database. Typical use cases include syncing data from operational databases to analytical databases, aggregating data across systems, and preparing data for reporting, search, or downstream applications.

In this kind of task, users often do not need complex AI capabilities. The core problem is how to put reading, transformation, and writing into one clear, stable, maintainable pipeline instead of scattering logic across SQL, scripts, and temporary jobs.

In this scenario, DPILOT is first a `source -> transforms -> sink` processing engine. Even without AI workflows, it can use a unified job model to complete cross-database sync, structured processing, and result persistence in one configuration.

## Typical Users

- Data development engineers
- Data platform engineers
- Business application engineers
- Technical teams that need data movement and data cleanup

## Problems Users Need To Solve

- Data is scattered across MySQL, PostgreSQL, Doris, and other systems, making cross-database sync expensive
- Even simple processing requires a large amount of SQL, scripts, and scheduling logic
- Large tables are easy to overload if read all at once
- Data synchronization and data transformation are often handled by separate tools, so the pipeline is fragmented

## How DPILOT Solves It

- Use `job.yaml` to define `source`, `sink`, and `transforms`
- Use `projection` for field selection, renaming, and overwrite behavior
- Use `filter` to restrict the data range
- Use `incremental_field` or `rownum_order_field` for pagination, batch processing, and continuous execution
- Use the Web Portal to create, edit, start, and observe jobs

## What This Scenario Overview Should Emphasize

- Users typically read from one business or analytical database and write the cleaned result into another
- The processing logic is mainly field mapping, filtering, and incremental synchronization, and may not require AI
- DPILOT's value is replacing scattered scripts and temporary jobs with one unified job configuration
- The easiest way to understand the product is to start from the simplest synchronization job

## Typical Example

For example, sync an order table from MySQL into PostgreSQL or Doris:

- Select only the needed fields
- Filter invalid data
- Process new data incrementally by primary key
- Write the result into a target table for later analysis

This is a good starting point when you first want to consolidate data from multiple databases before feeding it into analytics, reporting, search, or downstream business applications.
