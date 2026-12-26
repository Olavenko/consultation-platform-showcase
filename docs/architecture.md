# Architecture

One Go server and one PostgreSQL database. Go serves the JSON API and, in production, the built React app too:
one binary and one domain, behind Caddy.

## Layers

Every feature has three files with one job each:

| File         | Job                                | Must not                    |
| ------------ | ---------------------------------- | --------------------------- |
| `handler.go` | HTTP: read the request, write JSON | Contain SQL or rules        |
| `service.go` | Business rules and validation      | Know about HTTP or SQL      |
| `store.go`   | SQL                                | Decide who may do something |

- Features don't import each other. Shared code lives in one `platform` package.
- A service depends on a small interface declared next to it, so its tests use an in-memory fake.
- Everything is wired by hand in `main.go`: store, then service, then handler. There is no DI framework.

## Who can call what

```mermaid
flowchart TD
    R[Request] --> X[Refuse cross-site writes]
    X --> Q{Path}
    Q -->|public| PM[Public mux]
    Q -->|client area| CM[RequireClient] --> CX[Client mux]
    Q -->|admin area| AM[RequireAdmin] --> AX[Admin mux]
```

A route is protected because of the mux it is registered on. Admins and clients have separate tables, sessions, and cookies,
so a client session never opens an admin route.

## Playing a paid lesson

```mermaid
sequenceDiagram
    participant B as Browser
    participant S as Go API
    participant D as PostgreSQL
    participant V as Video provider
    B->>S: Ask to play a lesson
    S->>D: Is the purchase confirmed and the lesson open?
    alt no access
        S-->>B: Refused, the provider is never called
    else access
        S->>V: Request a one-time playback link
        V-->>S: Short-lived link
        S-->>B: Link (never cached)
    end
```

The video ID never appears in the course data, and the provider's secret never leaves the server.
The video host is behind an interface, so it can change without touching the access rules.

## Testing

- **Unit tests** use in-memory fakes and need no database.
- **Store tests** check the rules that live in SQL. They run against a separate PostgreSQL database, and refuse to start if its name doesn't end with `_test`.
- **Frontend tests** cover the pure logic, such as watch progress and course sections.
