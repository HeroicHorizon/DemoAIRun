# demo Specification

## Purpose
Demo

## Requirements

### Requirement: Demo acceptance criterion 1 (#1)
The system SHALL meet this acceptance criterion: Compose and connectivity: Compose brings up all three services. The frontend reaches the backend. The backend connects to MongoDB.

#### Scenario: Criterion 1
- **WHEN** the change is in place
- **THEN** Compose and connectivity: Compose brings up all three services. The frontend reaches the backend. The backend connects to MongoDB.

### Requirement: Demo acceptance criterion 2 (#1)
The system SHALL meet this acceptance criterion: Create: a valid user is persisted. A duplicate email returns 409 and the form shows "A user with this email already exists.". Missing fields or an invalid email return a validation error with no record created.

#### Scenario: Criterion 2
- **WHEN** the change is in place
- **THEN** Create: a valid user is persisted. A duplicate email returns 409 and the form shows "A user with this email already exists.". Missing fields or an invalid email return a validation error with no record created.

### Requirement: Demo acceptance criterion 3 (#1)
The system SHALL meet this acceptance criterion: Read:

#### Scenario: Criterion 3
- **WHEN** the change is in place
- **THEN** Read:

### Requirement: Demo acceptance criterion 4 (#1)
The system SHALL meet this acceptance criterion: Update: changes persist, updatedAt is refreshed, and an email that belongs to another user returns 409.

#### Scenario: Criterion 4
- **WHEN** the change is in place
- **THEN** Update: changes persist, updatedAt is refreshed, and an email that belongs to another user returns 409.

### Requirement: Demo acceptance criterion 5 (#1)
The system SHALL meet this acceptance criterion: Status: ACTIVE and INACTIVE toggles persist. An unsupported value returns 400.

#### Scenario: Criterion 5
- **WHEN** the change is in place
- **THEN** Status: ACTIVE and INACTIVE toggles persist. An unsupported value returns 400.

### Requirement: Demo acceptance criterion 6 (#1)
The system SHALL meet this acceptance criterion: Delete: after confirmation the document is removed. Cancelling sends no request. An unknown ID returns 404.

#### Scenario: Criterion 6
- **WHEN** the change is in place
- **THEN** Delete: after confirmation the document is removed. Cancelling sends no request. An unknown ID returns 404.

### Requirement: Demo acceptance criterion 7 (#1)
The system SHALL meet this acceptance criterion: List behaviour:

#### Scenario: Criterion 7
- **WHEN** the change is in place
- **THEN** List behaviour:

### Requirement: Demo acceptance criterion 8 (#1)
The system SHALL meet this acceptance criterion: Dashboard: total, active and inactive counts match the database and refresh after every mutation.

#### Scenario: Criterion 8
- **WHEN** the change is in place
- **THEN** Dashboard: total, active and inactive counts match the database and refresh after every mutation.

### Requirement: Demo acceptance criterion 9 (#1)
The system SHALL meet this acceptance criterion: Errors and context:

#### Scenario: Criterion 9
- **WHEN** the change is in place
- **THEN** Errors and context:

### Requirement: Demo acceptance criterion 10 (#1)
The system SHALL meet this acceptance criterion: Tests and configuration: backend unit tests and frontend component tests exist and pass. There are no hardcoded secrets or connection details.

#### Scenario: Criterion 10
- **WHEN** the change is in place
- **THEN** Tests and configuration: backend unit tests and frontend component tests exist and pass. There are no hardcoded secrets or connection details.
