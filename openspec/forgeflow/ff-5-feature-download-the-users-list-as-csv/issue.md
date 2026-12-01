# [Feature]: Download the users list as CSV

- Request: `GH-HeroicHorizon/DemoAIRun#5`
- Type: feature
- Opened by: heroichorizon
- Repository: `local:/Users/balajivdongare/go/src/github.com/DemoAIRun`, base branch `main`

## Description

Let people download the users list as a CSV file from the users page.

## Acceptance criteria

- Given 3 users, when I press Export CSV, then users.csv has a header row and 3 data rows
- Given the status filter is ACTIVE, when I press Export CSV, then only ACTIVE users are in the file
- Given a user whose first name contains a comma, when I export, then the field is quoted correctly

## dependencies

none

## expected_behavior

Pressing Export CSV downloads users.csv with one row per matching user and the columns id, firstName, lastName, email, phone, department, designation, status, createdAt, updatedAt

## objective

People can analyse the user list in a spreadsheet without copying rows by hand

## out_of_scope

- Excel (.xlsx) export
- Login or admin roles (the app has none today)

## problem_statement

The users page shows one page of users at a time, so reporting on all users means copying page after page

## scope

- A `GET /api/v1/users/export` endpoint that streams the users as CSV, using the same search and status filters as the list
- An Export CSV button on the users page

## security_compliance

none. The export is available to the same callers as the existing users endpoints, because the app has no login today

## technical_constraints

Go standard library only (encoding/csv); stream rows with the existing repository and do not add dependencies
