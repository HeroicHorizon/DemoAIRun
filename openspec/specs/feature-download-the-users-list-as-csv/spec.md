# feature-download-the-users-list-as-csv Specification

## Purpose
[Feature]: Download the users list as CSV

## Requirements

### Requirement: [Feature]: Download the users list as CSV acceptance criterion 1 (#5)
The system SHALL meet this acceptance criterion: Given 3 users, pressing Export CSV gives users.csv with 1 header row and 3 data rows.

#### Scenario: Criterion 1
- **WHEN** the change is in place
- **THEN** Given 3 users, pressing Export CSV gives users.csv with 1 header row and 3 data rows.

### Requirement: [Feature]: Download the users list as CSV acceptance criterion 2 (#5)
The system SHALL meet this acceptance criterion: Given the status filter is ACTIVE, only ACTIVE users are in the file.

#### Scenario: Criterion 2
- **WHEN** the change is in place
- **THEN** Given the status filter is ACTIVE, only ACTIVE users are in the file.

### Requirement: [Feature]: Download the users list as CSV acceptance criterion 3 (#5)
The system SHALL meet this acceptance criterion: Given a user whose first name contains a comma, that field is quoted correctly, so the CSV parses back to the original value.

#### Scenario: Criterion 3
- **WHEN** the change is in place
- **THEN** Given a user whose first name contains a comma, that field is quoted correctly, so the CSV parses back to the original value.

### Requirement: [Feature]: Download the users list as CSV acceptance criterion 4 (#5)
The system SHALL meet this acceptance criterion: The columns are, in order: id, firstName, lastName, email, phone, department, designation, status, createdAt, updatedAt.

#### Scenario: Criterion 4
- **WHEN** the change is in place
- **THEN** The columns are, in order: id, firstName, lastName, email, phone, department, designation, status, createdAt, updatedAt.
