# Team Management

## Scenario Definition

This page is for management tasks that organize people and collaboration boundaries from the team perspective. It is suitable when one DPILOT platform serves multiple business groups or project groups and someone needs to maintain organizational structure, memberships, and collaboration boundaries centrally.

Once the platform moves from individual trial usage to shared multi-user usage, administrators must decide not only how to create accounts, but also which team each user belongs to, how teams are isolated, how memberships are maintained, and how those settings evolve over time.

The focus here is not an individual job. It is platform governance. Once team structure and memberships are managed clearly, job isolation, permission boundaries, and team collaboration all become easier to operate.

This document describes the **Team Management** feature in the DPILOT Web console.

## What This Page Solves

This page answers: how do you organize people and collaboration boundaries by team?

If your goal is to create teams, maintain team members, and organize collaboration by team, start here. If your goal is to edit an individual user, reset a password, or add an existing user to the current team, [User Management](./user-management.md) is a better first stop.

## Feature Overview

The Team Management page is for administrators and mainly maintains organization and membership from the team perspective.

- Create teams
- Edit team display names
- View team member lists
- Create users
- Maintain team members while editing a team
- Delete empty teams

After signing in as an administrator, open `Organization and Permissions > Team Management` from the left navigation.

## What You Can Do

### Create a Team

Click **Create Team** in the upper-right corner to create a new team.

Required fields:

- Team identifier
- Display name

The team identifier is used internally and is usually required to be unique. The display name is used in the UI.

### Edit a Team

Click **Edit** in the list to modify team information.

Currently editable:

- Display name
- Team members

Currently not editable:

- Team identifier

While editing a team, you can add existing users to the team or remove users from it.

### View Team Members

The team list shows the member count for each team. Clicking the count opens the team member list, typically showing:

- Username
- Email
- Joined time

### Create a User

If a team is currently selected, the upper-right corner shows a **Create User** button.

When creating a user, you can fill in:

- Username
- Password
- Email (optional)
- Teams

The system requires each user to belong to at least one team, so at least one team must be selected.

### Delete a Team

You can delete a team through the **Delete** button, but you usually need to make sure it has no members first.

The `admin` team is the system administration group and cannot be deleted by default.

## Typical Uses

- Split teams by project or responsibility
- Create accounts for new collaborators and assign teams
- Maintain member lists from the team perspective
- Clean up unused empty teams

## Division of Responsibility With User Management

**Team Management** and **User Management** are closely related but have different responsibilities.

### Operations Completed in Team Management

- Create teams
- Edit team display names
- View team member lists
- Create users
- Maintain memberships from the team perspective
- Delete empty teams

### Operations Completed in User Management

- View users in the current team
- Edit existing users
- Reset passwords
- Invite existing users into the current team

If your goal is to create a brand-new account, start from **Team Management**.
