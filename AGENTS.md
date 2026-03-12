### OCI Registry Viewer — Global AGENT Guide

This document describes the project purpose, key use cases, and universal recommendations for all developers (backend, frontend, infrastructure, testing).

---

## 1. Project Purpose

- **Goal**: Provide a convenient web interface for viewing and analyzing OCI registries (Docker/OCI registry).
- **Core Idea**: Represent the registry as a **tree**:
  - Directories and logical groups — branches;
  - Repositories and their artifacts (images for different architectures) — leaves.
- Application deploys in a container and can run in **Docker/Podman/Kubernetes**.
- Cache and sessions stored in **Valkey** (Redis-fork).

---

## 2. Key Use Cases

- **Space Usage Analysis**:
  - Estimate directory size in registry;
  - Estimate repository size;
  - Estimate specific artifact (image) size.
- **Reusable Layers Analysis**:
  - Table *layers × tags* inside repository;
  - Find layers used by multiple tags;
  - Estimate storage optimization potential.
- **Registry Tree Navigation**:
  - Tree view of registry with expand/collapse capability;
  - View tags, sizes, repository counts in nodes;
  - Navigate to specific artifact details.
- **Artifact Filesystem Navigation**:
  - Display artifact files and directories as a tree;
  - Analyze permissions, owners, and sizes.

---

## 3. Main Feature: Tree Navigation

Interface is based on **trees** that look like tables:

- **Page 1 — Registry Tree**:
  - `name | repository count (for directory) | tags | size`;
  - Directories — branches;
  - Repositories and artifacts — leaves;
  - Branches can be collapsed and expanded.
- **Page 2 — Artifact Details**:
  - Artifact switcher panel (e.g., different architectures: x86, aarch64);
  - Three views:
    - **Filesystem** (file and directory tree of artifact);
    - **Layers** (list of layers and their sizes);
    - **Configuration** (information from manifests, except layers/files).
  - Analytics dashboard as *layers × tags* table.

All trees must support:
- Lazy loading;
- Pagination and filtering;
- Sorting (default — **by name**, alphabetically).

---

## 4. API and Interface Overview

### 4.1. API (High-Level)

Backend provides HTTP endpoints (JSON):

- **Registry Tree** (implemented):
  - `GET /api/v1/tree` — get **first level tree** (root directories and repositories);
  - `GET /api/v1/tree/{path}` — get **children by path** (for expanding branches);
  - Pagination support (`page`, `page_size`);
  - Sort by name (alphabetical).
- **Artifact Layers** (implemented):
  - `GET /api/v1/layers/{repo}?tag={tag}&architecture={arch}` — get layer information;
  - Response includes: layer number, digest (sha256), size, architecture.
- **Artifact Details** (in development):
  - Get filesystem information of artifact;
  - Get configuration from manifests (except layers/files).
- **Layers Analytics** (in development):
  - Endpoint returning *layers × tags* table:
    - For each layer — list of tags where it's used;
    - Foundation for reusable layers analysis.

Actual route list and data formats are maintained in:
- `backend/AGENT.md` — for backend developers;
- This global `AGENT.md` — for cross-team synchronization.

### 4.2. Interface (High-Level)

- Web UI on **React + TypeScript**, Feature-Sliced Design architecture.
- Main pages:
  - **Registry Tree Page**:
    - Tree table with columns: `name | repository count | tags | size`;
    - Hierarchy display with directory/repository/artifact icons;
    - Filtering and sorting — via parameters passed to backend.
  - **Artifact Details Page**:
    - Artifact switcher (architectures) at top;
    - Three tabs: filesystem, layers, configuration;
    - At bottom — *layers × tags* table.
- UI should be:
  - No loud colors;
  - Palette accents: **white and blue** (for dark theme — blue on dark background);
  - Smooth animations and readable fonts.

Interface details and components are described in `frontend/AGENT.md`.

---

## 5. Build, Lint, and Test Commands

### 5.1. Backend (Go)

**Development Environment**: Uses Nix with flake.nix (includes Go 1.25, golangci-lint, air).

```bash
# Run all unit tests
go test ./... -v -short

# Run a single test (specify package and test name)
go test -v -run TestFunctionName ./package/path

# Run tests with coverage
go test -cover ./...

# Run integration tests (requires real registry)
go test ./integration/... -v

# Run linter (golangci-lint)
golangci-lint run

# Build the application
go build -o bin/server ./cmd/server

# Run the server
go run ./cmd/server

# Format code
go fmt ./...

# Run go vet
go vet ./...
```

### 5.2. Frontend (React + TypeScript)

```bash
# Install dependencies (when package.json exists)
npm install

# Run development server
npm run dev

# Build for production
npm run build

# Run tests
npm test

# Run linter
npm run lint

# Format code
npm run format
```

---

## 6. Code Style Guidelines

### 6.1. General Principles

- **Self-documenting code**: Code should explain itself.
- **No obvious comments**: Don't write comments like "increment counter" or "create slice".
- **Comments only for**:
  - Non-obvious logic;
  - Non-trivial invariants and constraints;
  - Reasons for architectural decisions.
- **Simplicity and readability**:
  - Prefer simple and clear solutions over complex abstractions;
  - Don't optimize prematurely;
  - Follow language idioms (Go — Go-way, TypeScript — TS-way).
- **Explicit contracts**:
  - Any changes to data formats/endpoints must update:
    - `backend/AGENT.md` (technical side);
    - `frontend/AGENT.md` if frontend usage changes;
    - This global `AGENT.md` if needed.

### 6.2. Go Code Style

**Imports**:
- Group imports: standard library, third-party, project packages;
- Use blank line between groups;
- Example:
  ```go
  import (
      "context"
      "encoding/json"
      "time"

      "github.com/gorilla/mux"
      "github.com/google/go-containerregistry/pkg/v1/remote"

      "oci-backend/internal/registry"
      "oci-backend/internal/service"
  )
  ```

**Formatting**:
- Use `gofmt` (integrated in most editors);
- Indent with tabs, not spaces;
- Maximum line length: 100 characters (soft limit).

**Naming Conventions**:
- **Variables**: camelCase (`userName`, `repoPath`);
- **Constants**: PascalCase for exported, snake\_case for unexported (`MaxPageSize`, `default_timeout`);
- **Functions**: PascalCase for exported (`GetTree`), camelCase for unexported (`getUser`);
- **Packages**: short, lowercase, no underscores (`registry`, `fsview`);
- **Interfaces**: PascalCase, often with "-er" suffix (`Reader`, `Writer`).

**Types**:
- Use concrete types unless polymorphism needed;
- Prefer struct pointers (`*Struct`) for large structs;
- Use interfaces to define contracts.

**Error Handling**:
- Always handle errors explicitly (no `_` ignore);
- Return errors with context: `return fmt.Errorf("failed to fetch %s: %w", url, err)`;
- Use sentinel errors for known conditions: `var ErrNotFound = errors.New("not found")`;
- Wrap errors with `fmt.Errorf` and `%w` for context;
- Log errors with appropriate level and context.

**Context Usage**:
- Pass `context.Context` as first argument to functions doing I/O or long operations;
- Use `context.WithTimeout` for operations with deadlines;
- Check `ctx.Err()` in loops.

**Logging**:
- Use structured logging (e.g., `sirupsen/logrus`);
- Log at appropriate level: Debug, Info, Warn, Error;
- Include relevant context in log messages.

### 6.3. TypeScript/React Code Style

**Imports**:
- Use absolute imports with path aliases (`@/components/Button`);
- Group: React/framework, external libraries, project modules;
- Example:
  ```typescript
  import { useState, useEffect } from 'react';
  import { useQuery } from '@tanstack/react-query';
  import { Button } from '@/shared/ui';
  import { ArtifactEntity } from '@/entities/artifact';
  ```

**Formatting**:
- Use Prettier for code formatting;
- Use ESLint for linting;
- Follow 100-character line limit.

**Naming**:
- **Variables/functions**: camelCase;
- **Components/classes**: PascalCase;
- **Files**: kebab-case for components (Button.tsx), PascalCase for component files;
- **Constants**: UPPER\_SNAKE_CASE.

**Types**:
- Use TypeScript strict mode;
- Prefer interfaces for object shapes, types for unions/intersections;
- Avoid `any`, use `unknown` if type is truly unknown;
- Export types that are used across modules.

**React Patterns**:
- Use functional components with hooks;
- Keep components small and focused;
- Extract custom hooks for reusable logic;
- Use proper TypeScript types for props.

---

## 7. Testing

### 7.1. Unit Tests

- **Location**: `*_test.go` files next to source code (Go), alongside components (React).
- **Naming**: `Test<FunctionName>`, `Test<ComponentName>`.
- **Structure**: AAA pattern — Arrange, Act, Assert.

### 7.2. Integration Tests

- **Go**: Located in `integration/` directory, require real registry connection.
- **React**: Use testing-library/react for component tests, mock API calls.

### 7.3. Test Commands

```bash
# Go: Run single test
go test -v -run TestFunctionName ./path/to/package

# Go: Run tests in specific file
go test -v ./path/to/package -run TestFunctionName

# Go: Run with coverage for specific package
go test -cover ./path/to/package

# React: Run tests in watch mode
npm test -- --watch

# React: Run tests with coverage
npm test -- --coverage
```

---

## 8. Agent Workflow and TODO

Each developer (agent) follows this cycle when working on a feature:

1. **Formulate TODO**:
   - Before starting, describe tasks for the specific feature:
     - Which entities will be affected;
     - Which endpoints/components/stores need to be added or changed;
     - Which tests need to be written.
   - TODO is recorded in:
     - For backend — see `backend/AGENT.md` or dedicated TODO file;
     - For frontend — see `frontend/AGENT.md` or dedicated TODO file.

2. **Implement iteratively**:
   - Small, well-defined changes;
   - Separate commits for logic, tests, and refactoring when possible.

3. **Write tests during development, not after**:
   - Add unit/component tests for new logic immediately;
   - Use tests to fix regressions.

4. **Run tests**:
   - After every logic change;
   - Before merging to main branch.

5. **Update TODO**:
   - Mark completed items;
   - Add new items if additional tasks emerge.

6. **Update documentation**:
   - After completing a feature:
     - Update local `AGENT.md` (backend or frontend);
     - Update this global `AGENT.md` if needed:
       - Add/clarify API route descriptions;
       - Describe new response formats, filtering, or visual components.

---

## 9. AGENT Document Roles and Responsibilities

- **`AGENT.md` (global, this file)**:
  - Source of truth for:
    - Project goals;
    - Key use cases;
    - General engineering practices;
    - High-level API and interface overview.
- **`backend/AGENT.md`**:
  - Detailed guide for Go developers;
  - Contains:
    - Module structure;
    - API endpoint list and data formats;
    - Pagination, filtering, session, cache requirements;
    - Testing practices and examples.
- **`frontend/AGENT.md`**:
  - Detailed guide for frontend developers;
  - Contains:
    - Project structure by Feature-Sliced Design;
    - Page and main component schemas;
    - UX/UI requirements, session behavior, API interaction;
    - Testing and extensibility expectations.

Any new significant capabilities/limitations must be reflected in at least one of these files, and when general principles change — in this global `AGENT.md`.


