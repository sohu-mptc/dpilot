# User Management

This page describes the **User Management** feature in the DPILOT Web console.

## What This Page Solves

This page answers: how do you manage existing users around the current team?

If your goal is to view users in the current team, edit user information, reset passwords, or add existing users into the current team, this is the relevant page. If your goal is to create teams or manage membership from the team perspective, start from [Team Management](./team-management.md).

## Feature Overview

DPILOT's user system is based on the `user + team` model:

- A user must belong to at least one team to log in
- Users in the `admin` team are treated as administrators
- After an administrator signs in, they can open `Organization and Permissions > User Management`
- The page header lets you switch the current team, and many actions are centered on that team

## Enter User Management

1. Sign in with an administrator account
2. Click `Organization and Permissions > User Management` in the left navigation
3. Check the current team shown at the top of the page

If your account is not in the `admin` team, this menu entry is not displayed.

## Role of the Current Team

Although administrators can view all user data in the system, the User Management page uses the current team as its main operating context:

- The page header shows the current team name
- The default user list only shows users who belong to the current team
- **Invite User** adds an existing user into the current team

If an administrator belongs to multiple teams, they can switch the current team first and then perform the related operation.

## What You Can Do on This Page

The current version mainly provides four capabilities:

- View the user list in the current team
- Edit an existing user's email and team memberships
- Reset a user's password
- Invite an existing user into the current team

The list usually includes:

- `ID`
- Username
- Email
- Teams
- Created time

## View User List

After entering the page, you can see users in the current team. A user can belong to multiple teams, so the **Teams** column may display multiple tags.

If a user is not in the current team, the user does not appear in the list even if they belong to other teams.

## Edit a User

Click **Edit** in the list to modify user information.

Currently editable:

- Email
- Teams

Currently not editable:

- Username
- Created time

### Notes When Editing

- Username is read-only in the edit dialog
- The teams field is required, and at least one team must remain
- The team dropdown shows existing teams in the system

For administrators, the page allows assigning one user to multiple teams, which is useful for maintainers, testers, or multi-project collaborators.

## Reset Password

Click **Reset Password** to set a new password directly for the target user.

Typical cases:

- The user forgot the password
- Initial password delivery for a new account
- A maintainer needs to recover access for a test account

After reset, the user must sign in again with the new password.

## Invite a User Into the Current Team

Click **Invite User** in the upper-right corner to add an already existing account into the current team.

This action has several characteristics:

- It only shows users who have not joined the current team yet
- It does not create a new account
- After execution, the target user gains one more team membership

This is useful in cross-team collaboration. For example, a maintainer may already have an account but now needs to participate in another team's work.

## Division of Responsibility With Team Management

### Operations Completed in User Management

- View users in the current team
- Edit existing users
- Reset passwords
- Invite existing users into the current team

### Operations Completed in Team Management

- Create teams
- Edit team display names
- View team member lists
- Create users
- Maintain memberships from the team perspective
- Delete empty teams

If your goal is to create a brand-new account, use **Team Management** and click **Create User** there.

## Common Notes

### Why Does Login Fail With a "No Team" Message?

The current version requires every user to belong to at least one team. An administrator must assign the user to a team first.

### Why Can't I See the User Management Menu?

Only members of the `admin` team have administrator permissions.

### Why Can't I Find an Account in Invite User?

Usually one of these reasons:

- The account already belongs to the current team
- The account has not been created yet and must be created from Team Management first

### Why Can't a Team Be Deleted?

Team deletion is not done from User Management, but it is related to user membership. In the current version, a team can be deleted only when it has no members.

## Further Reading

- [Team Management](./team-management.md)
- [Job Isolation](./job-isolation.md)
