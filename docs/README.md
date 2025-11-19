# Development Knowledge Base

This directory contains the source of truth for the development process.

## Structure

- **[Requirements](./requirements)**: Business requirements and feature requests.
- **[Specs](./specs)**: Technical specifications and design documents.
- **[Tests](./tests)**: Test plans (Unit, Integration, E2E).
- **[ADR](./adr)**: Architecture Decision Records.

## Workflow

1.  **Define Requirement**: Create a new file in `requirements/REQ-XXX-name.md`.
2.  **Design Spec**: Create a technical spec in `specs/SPEC-XXX-name.md`, linking to the Requirement ID.
3.  **Plan Tests**: Create a test plan in `tests/TEST-XXX-name.md`, linking to the Requirement/Spec ID.
4.  **Implement**: Write code that satisfies the Spec and passes the Test Plan.
