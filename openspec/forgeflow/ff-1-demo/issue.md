# Demo

- Request: `GH-HeroicHorizon/DemoAIRun#1`
- Type: change
- Opened by: heroichorizon
- Repository: `HeroicHorizon/DemoAIRun`, base branch `main`

## Description

Build a full-stack **User Management Web Application** using **React (TypeScript)**, **Golang**, and **MongoDB**. The application must support the complete user management lifecycle: creating, viewing, updating, activating, deactivating, searching, filtering, and deleting user records.

## Acceptance criteria

- Given a clean development environment, when the documented Docker Compose command is executed, then the frontend, backend, and MongoDB services start successfully.
- Given the application is running, when the frontend loads, then it successfully communicates with the Go backend.
- Given the backend starts, then it successfully establishes a MongoDB connection.
- Given valid user information, when the Add User form is submitted, then a new user record is created in MongoDB.
- Given an email address already exists, when another user is created with the same email, then the API rejects the request with HTTP `409 Conflict`.
- Given mandatory fields are missing, when the form is submitted, then validation errors are displayed and no record is created.
- Given an invalid email address, when the form is submitted, then the request is rejected with a validation error.
- Given registered users exist, when the User Management page is opened, then all matching users are displayed.
- Given a valid user ID, when user details are requested, then the API returns the corresponding user record.
- Given a malformed user ID, when details are requested, then the API returns HTTP `400 Bad Request`.
- Given a well-formed but nonexistent user ID, when details are requested, then the API returns HTTP `404 Not Found`.
- Given an existing user, when valid updated information is submitted, then the changes are persisted in MongoDB.
- Given an existing user, when the email is changed to one already assigned to another user, then the API rejects the update with HTTP `409 Conflict`.
- Given a successful update, then the `updatedAt` timestamp is refreshed.
- Given an `ACTIVE` user, when the status is changed to `INACTIVE`, then the updated status is persisted in MongoDB.
- Given an `INACTIVE` user, when the status is changed to `ACTIVE`, then the updated status is persisted in MongoDB.
- Given an unsupported status value, when the status update API is called, then the API rejects the request with HTTP `400 Bad Request`.
- Given an existing user, when deletion is confirmed, then the corresponding MongoDB document is permanently deleted.
- Given the deletion confirmation is cancelled, then no delete API request is sent.
- Given a nonexistent user ID, when the delete API is called, then the API returns HTTP `404 Not Found`.
- Given multiple users exist, when searching by first name, last name, or email, then matching records are returned.
- Given users with different statuses, when `ACTIVE` is selected, then only active users are displayed.
- Given users with different statuses, when `INACTIVE` is selected, then only inactive users are displayed.
- Given the total number of users exceeds the configured page size, when navigating to the next page, then the next set of records is displayed.
- Given no users match the current search term or status filter, when the listing loads, then the table shows zero data rows and displays the message "No users found."
- Given users exist, when the dashboard loads, then the total user count matches the number of registered records.
- Given users with different statuses, then the active and inactive counts match the corresponding database records.
- Given a user is created, updated, activated, deactivated, or deleted, then the dashboard statistics reflect the latest data.
- Given MongoDB is unavailable, when an API request requires database access, then the backend returns HTTP `503 Service Unavailable`, and the response body contains no stack trace, database connection string, or host name.
- Given an API request is cancelled, then the backend propagates context cancellation to database operations.
- Given backend business logic is implemented, then corresponding unit tests exist and pass.
- Given frontend components are implemented, then corresponding component tests exist and pass.
- Given the application runs locally, then all required configuration is supplied through environment variables, with no hardcoded secrets or connection details.

## dependencies

- React and Node.js development environment.
- Golang development environment.
- MongoDB instance.
- Official MongoDB Go Driver.
- Docker and Docker Compose for local development.

No external authentication provider or third-party business service is required.

## expected_behavior

1. On application start, the user sees a dashboard with total, active, and inactive user counts.
2. Navigating to **User Management** displays the list of registered users.
3. Selecting **Add User** displays a form for entering user information.
4. Submitting valid user information calls the Go API, which validates the request and persists the record in MongoDB.
5. Submitting a user with an existing email is rejected, and the message "A user with this email already exists." is displayed on the form.
6. Selecting an existing record displays the complete user details.
7. Editing an existing record persists the changes and refreshes the displayed record.
8. Activating or deactivating a user updates their status and reflects the change in the listing.
9. Selecting **Delete** displays a confirmation dialog; after confirmation, the backend permanently deletes the MongoDB document.
10. Searching by name or email displays matching records.
11. Filtering by status displays only matching users.
12. Navigating between pages retrieves the corresponding records via backend pagination.
13. If the backend or database is unavailable, the frontend displays the error notification "Unable to reach the server. Please try again later." instead of failing silently.
14.

## objective

Provide a centralized web application for managing user information throughout its lifecycle. Administrators or authorized operators will maintain user records through a React frontend backed by Golang REST APIs and MongoDB persistence.

The goal is a functional, modular, and maintainable foundation that can later be extended with authentication, authorization, role management, and audit capabilities.

## out_of_scope

- User authentication and login.
- Role-Based Access Control (RBAC).
- Password management.
- Email and SMS notifications.
- Social login and external identity provider integration.
- Multi-tenancy.
- User import/export.
- Audit history and activity tracking.
- Bulk user operations.
- Advanced reporting and analytics.
- Kubernetes deployment and cloud infrastructure provisioning.

These may be delivered as separate future enhancements.

## problem_statement

There is currently no centralized application to manage user records and their lifecycle.

Users need a dedicated interface to create, retrieve, update, activate, deactivate, and delete user records. Without it, user information cannot be consistently maintained or managed from a single place.

A lightweight full-stack application is required to provide these capabilities with persistent storage and proper API-level validation.

## scope

**1. Frontend (React + TypeScript)**

- Responsive React web application.
- **Dashboard** showing:
  - Total users
  - Active users
  - Inactive users
- **User Management** listing page.
- **Add User** form.
- **Edit User** form.
- **User Details** view.
- Tabular user listing with the following columns:
  - User ID
  - First Name
  - Last Name
  - Email Address
  - Phone Number
  - Department
  - Designation
  - Status
  - Created Date
  - Updated Date
- Search by name (first/last) and email.
- Filter by `ACTIVE` / `INACTIVE` status.
- Pagination (server-side).
- Row actions: **View**, **Edit**, **Activate/Deactivate**, **Delete**.
- Confirmation dialog before deleting a user.
- Success and error notifications for all API operations.
- Client-side form validation.
- Empty-state message when no users match.

**2. Backend (Golang)**

- RESTful APIs in Go.
- Modular architecture with separate **Handler → Service → Repository** layers.
- Endpoints:

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/users` | Create a new user |
| GET | `/api/v1/users` | List users with pagination, search, and filtering |
| GET | `/api/v1/users/{id}` | Retrieve user details |
| PUT | `/api/v1/users/{id}` | Update user information |
| PATCH | `/api/v1/users/{id}/status` | Activate or deactivate a user |
| DELETE | `/api/v1/users/{id}` | Permanently delete a user |

- Request validation and a consistent API response structure.
- Appropriate HTTP status codes (e.g. `200`, `201`, `400`, `404`, `409`, `500`, `503`).
- Handling of invalid user IDs and missing records.
- Handling of duplicate email addresses.
- Centralized error handling.
- Request context propagation and cancellation through to the database.
- Graceful HTTP server shutdown.
- Structured application logging.

**3. Database (MongoDB)**

- Integrate MongoDB using the official MongoDB Go Driver.
- `users` collection.
- MongoDB `ObjectID` as the user identifier.
- User document structure:

```json
{
  "_id": "ObjectId",
  "firstName": "John",
  "lastName": "Doe",
  "email": "john.doe@​example.com",
  "phone": "+911234567890",
  "department": "Engineering",
  "designation": "Software Engineer",
  "status": "ACTIVE",
  "createdAt": "2026-10-30T10:00:00Z",
  "updatedAt": "2026-10-30T10:00:00Z"
}
```

- Unique index on `email`.
- Maintain `createdAt` and `updatedAt` timestamps.
- Validate ObjectIDs before database operations.
- Appropriate database error handling.
- Pagination, search, and filtering executed at the database query level.

**4. User Lifecycle Management**

1. Create a user.
2. Retrieve and view user information.
3. Update user information.
4. Activate an inactive user.
5. Deactivate an active user.
6. Permanently delete a user.

User status supports only `ACTIVE` and `INACTIVE`.

**5. Project Structure and Configuration**

- Separate frontend and backend applications.
- Configuration externalized through environment variables.
- `.env.example` files for frontend and backend.
- Dockerfiles for frontend and backend.
- Docker Compose configuration to run frontend, backend, and MongoDB locally.
- README with setup, configuration, execution, and testing instructions.

**6. Testing**

- Unit tests for backend handlers, services, and business logic.
- Repository tests covering MongoDB operations.
- API integration tests.
- Frontend component tests.
- Coverage of all CRUD operations and error scenarios.
- Verification of duplicate email handling and invalid input scenarios.

## security_compliance

- Validate all incoming API requests on the backend, regardless of frontend validation.
- Prevent MongoDB query injection by using structured BSON filters and validated input (e.g. escape regex input used for search).
- Use parameterized/structured database operations only.
- Do not expose MongoDB credentials or sensitive configuration in frontend code.
- Configure CORS to allow only the configured frontend origin.
- Limit and validate incoming request payload sizes.
- Do not expose internal stack traces, database credentials, or infrastructure details in API responses.
- No passwords or authentication-related personal data are collected in this version.
- No additional regulatory or compliance requirements apply to this MVP.

## technical_constraints

- **Frontend:** React with TypeScript.
- **Backend:** Golang.
- **Database:** MongoDB, accessed via the official MongoDB Go Driver.
- **Communication:** REST APIs over HTTP/JSON.
- Follow **Handler → Service → Repository** separation in the backend.
- Use MongoDB `ObjectID` for user identifiers.
- Enforce email uniqueness through a MongoDB unique index.
- Implement server-side pagination, searching, and filtering.
- Use Go `context` for request lifecycle and database operations.
- Use environment variables for all configuration.
- Do not introduce microservices or unnecessary distributed-system complexity.
- Do not use mocked or hardcoded user data as a substitute for real backend and MongoDB integration.
- All CRUD operations must work end-to-end against a real MongoDB instance.
- Frontend and backend must be independently buildable and testable.
-
