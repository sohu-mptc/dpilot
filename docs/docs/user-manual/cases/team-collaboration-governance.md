# Team Collaboration and Platform Governance

## Scenario Definition

This scenario solves the problem of how multiple people collaborate on the same DPILOT platform. DPILOT is not only a single-machine scripting tool. It also provides a Web Portal, user accounts, team boundaries, and platform configuration, so it is suitable for team-scale use.

Once the platform moves from personal trial usage to shared usage by multiple teams, this scenario becomes important.

It is suitable when one platform serves multiple business groups. DPILOT supports user management, team isolation, platform connection configuration, and job isolation. Administrators can maintain database, Kafka, Dify, and N8N configuration centrally, while team members create and manage jobs within their own team boundaries.

This improves collaboration efficiency on a shared platform while keeping permission boundaries clear, configuration centralized, and runtime governance controllable.

## Typical Users

- Platform administrators
- Team leads
- Business engineering teams that collaborate across teams
- Maintainers who need to manage platform access centrally

## Problems Users Need To Solve

- Who can log in, and which team each user belongs to
- How jobs are isolated between teams to avoid visibility leaks and mistakes
- Which users can manage accounts, teams, and platform connection settings
- How Dify, DPilot, and N8N configuration is maintained centrally

## How DPILOT Solves It

- Users log in and collaborate through a `user + team` model
- Job visibility is isolated by the current team
- Administrators can manage teams, users, and memberships
- The platform configuration page maintains Dify, DPilot, and N8N connections centrally
- One user can join multiple teams and switch the current team to enter a different data context

## What This Scenario Overview Should Emphasize

- DPILOT is intended to be a team-scale data platform, not a personal script helper
- Job isolation takes effect by team context rather than by mixing all jobs under one personal view
- Administrators are responsible for users, teams, and platform configuration
- The example should show multiple business groups sharing one platform while remaining isolated

## Typical Example

For example, one platform serves a content operations team, a data analytics team, and a risk control team:

- Each team maintains its own jobs
- After users log in, they only see jobs and progress for the current team
- Administrators can create teams, create users, and adjust memberships
- Platform maintainers configure databases, Kafka, Dify, and N8N centrally so multiple jobs can reuse them

This reduces repeated configuration work and lowers governance cost in cross-team collaboration.
