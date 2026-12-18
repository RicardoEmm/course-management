# Course Management

Serverless API for course management, with a **DynamoDB single-table** data model,
**AWS Lambda functions in Go**, and infrastructure managed with **Terrafor**.

## Stack

- Go
- AWS Lambda
- Amazon API Gateway (HTTP API)
- Amazon DynamoDB (on-demand)
- Terraform

## Entities

Students, courses, modules (each belongs to one course), and enrollments (link a student to a
course, with enrollment date and progress).

## Data Model

Table `courses` with a `PK`/`SK` and one global secondary index: `GSI1`.

| **Entity** | **PK**                | **SK**                           | **GSI1PK**            | **GSI1SK**                        |
| ---------- | --------------------- | -------------------------------- | --------------------- | --------------------------------- |
| Course     | `COURSE#<courseId>`   | `METADATA`                       | `CATEGORY#<category>` | `STATUS#ACTIVE#COURSE#<courseId>` |
| Module     | `COURSE#<courseId>`   | `MODULE#<order>`                 | -                     | -                                 |
| Student    | `STUDENT#<studentId>` | `PROFILE`                        | -                     | -                                 |
| Enrollment | `COURSE#<courseId>`   | `ENROLLMENT#STUDENT#<studentId>` | `STUDENT#<studentId>` | `ENROLLMENT#COURSE#<courseId>`    |

## Access Patterns

| Pattern | Query                                     | Operation         |
| ------- | ----------------------------------------- | ----------------- |
| AP1     | Get a course by ID                        | `GetItem`         |
| AP2     | List a course's modules in order          | `Query` on `PK`   |
| AP3     | List the courses a student is enrolled in | `Query` on `GSI1` |
| AP4     | List the students enrolled in a course    | `Query` on `PK`   |
| AP5     | List active courses in a category         | `Query` on `GSI1` |
