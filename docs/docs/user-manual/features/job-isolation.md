# Job Isolation

This page explains the team-based job isolation model in DPILOT and how it appears in the Web console.

## What This Page Solves

This page answers: why do the visible jobs and job tracking results change when the same person switches teams?

If you need to understand job visibility, current team context, and cross-team collaboration boundaries on a shared platform, this is the key page.

## Design Goal

One of the core reasons for introducing the concept of **team** is to isolate jobs between teams:

1. Every job belongs to one team
2. Members of a team can only see jobs under their currently selected team
3. If a user belongs to multiple teams, the platform uses the **current team** as the visibility boundary

That means jobs are not isolated per individual. They are isolated by the current team context.

## How the Web UI Determines the Current Team

DPILOT Web provides a team switcher at the top of the page. After login, the frontend selects one of the user's teams as the current team.

Current behavior:

- After login, if there is no valid local team selection, the frontend picks the first team the user belongs to
- When the user switches teams, the frontend stores the selection in browser local storage as `current_team`
- After switching, the page refreshes so every screen reloads data under the new team

So the current team is not a temporary page filter. It is the data context of the current console session.

## How the Current Team Is Passed to the Backend

The Web request layer automatically reads `current_team` from `localStorage` and sends:

- `X-Current-Team: <current-team-id>`

This is important because it tells the backend which team's data should be returned for job-related requests.

Unless a request explicitly overrides that header, platform requests automatically include the current team.

## Isolation Behavior in Job Management

The Job Management page does not apply extra team filtering on the frontend. It directly requests the job list under the current team context.

Main actions on the page:

- View job list
- Create jobs
- Edit jobs
- Start and stop jobs
- Delete jobs and batch delete jobs

All of these rely on the same job APIs, and the requests automatically include `X-Current-Team`. In practice, that means:

- If the current team is `product`, the page shows only `product` jobs
- If the current team is `testing`, the page shows only `testing` jobs
- When the same user switches teams, the job list switches with it

So the page does not show "all jobs I have ever created". It shows "all jobs owned by the current team".

## Isolation Behavior in Job Tracking

The Job Tracking page first loads the jobs visible to the current team and lets the user choose one job to track.

Interaction flow:

1. Load the job list under the current team
2. Show those jobs in the selector
3. After the user picks one, load execution progress for that job

That means Job Tracking does not implement a separate isolation mechanism. It inherits team isolation from the job list:

- If a job does not belong to the current team, it will not appear in the selector
- If it is not selectable, the user cannot inspect its progress from this page

This keeps Job Management and Job Tracking aligned to the same team boundary.

## Visibility Rules for Multi-Team Users

If a user belongs to multiple teams, for example `product` and `testing`, visibility follows the current team.

### When `product` Is Selected

- The user can see all `product` jobs
- The user can track progress for `product` jobs
- The user cannot see `testing` jobs
- The user cannot select `testing` jobs in Job Tracking

### When `testing` Is Selected

- The user can see all `testing` jobs
- The user can track progress for `testing` jobs
- The user cannot see `product` jobs

So multi-team membership does not mean seeing all teams at once. It means switching views between teams.

## Relationship to Permissions

Team isolation and administrator identity are two different dimensions:

- Whether a user belongs to `admin` determines whether the user can access admin pages such as account management
- The current team determines which team's job data appears on job-related pages

Even if an administrator can manage users and teams, job-related pages still request and render data by current team.

## Usage Recommendations

- Create teams by business boundary, such as `product`, `testing`, or `operations`
- Add users only to teams they really need to participate in
- Before checking job lists or progress, confirm the current team in the page header
- If a job seems missing, first verify whether the correct team is selected

## Common Questions

### Why Does the Job List Change When the Same User Switches Teams?

Because job visibility is isolated by the current team. After switching teams, the platform reloads job data for the new team.

### Why Can I Manage Multiple Teams but Not See All Jobs Together?

Because the current design goal is team-based isolation, not mixed cross-team display.

### Why Can't I Find Another Team's Job in Job Tracking?

Because the job selector itself comes from the current team's job list. Jobs from other teams do not appear there.
