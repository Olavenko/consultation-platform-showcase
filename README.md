# Consultation Platform — Showcase

[![samples](https://github.com/Olavenko/consultation-platform-showcase/actions/workflows/samples.yml/badge.svg)](https://github.com/Olavenko/consultation-platform-showcase/actions/workflows/samples.yml)

An Arabic (RTL) platform for a family counselor: bookings, paid video courses, and an admin dashboard.
Built for a real client with a **Go** API, **PostgreSQL**, and a **React** frontend.

**Live site:** <https://drahlambastawy.com>

> The full source code is private because it belongs to a client project.
> This repository shows how it is designed, plus a few real, runnable code samples.

![Course page](screenshots/course.jpg)

## What it does

- **Visitors** browse services and articles, and book a session without an account.
- **Clients** create an account, buy a course, and watch it as its stages open.
- **The consultant** runs everything from one dashboard: content, bookings, purchases, reviews, and messages to buyers.

## Stack

| Area       | Choice                                         |
| ---------- | ---------------------------------------------- |
| Backend    | Go 1.27, standard `net/http`, `log/slog`       |
| Database   | PostgreSQL 17, `pgx/v5`, plain SQL (no ORM)    |
| Migrations | `golang-migrate`                               |
| Frontend   | React 19, Vite, Tailwind CSS                   |
| Video      | DRM streaming with one-time playback links     |
| Production | Linux VPS, systemd, Caddy with automatic HTTPS |

## Architecture

```mermaid
flowchart LR
    B[Browser] -->|HTTPS| C[Caddy]
    C --> G[Go server]
    G -->|"/api"| A[JSON API]
    G -->|"other paths"| R[Embedded React build]
    A --> P[(PostgreSQL)]
    A --> V[Video provider]
    A --> M[Email provider]
```

The Go code is organized by feature, and every feature has the same three layers:

```text
handler.go (HTTP only)  ->  service.go (business rules)  ->  store.go (SQL only)
```

More in [docs/architecture.md](docs/architecture.md).

## Engineering highlights

- **Protected by construction.** Admin routes are registered on their own mux behind one middleware, so a new route can't be left open by forgetting a check.
- **Safe under concurrency.** Status changes carry the expected old status in the `WHERE`, so two requests can't both win.
- **No background jobs for dates.** A stage opens because its date has passed when it is read, not because a job ran.
- **Never trust the client.** Prices come from the database, file types are detected from content, and photos are decoded and re-encoded before they are saved.
- **One binary.** The API and the React app ship as a single file.

The reasons and trade-offs are in [docs/decisions.md](docs/decisions.md).

## In numbers

| Backend                 | December 2026 |
| ----------------------- | ------------- |
| Go code (without tests) | ~12,700 lines |
| Go tests                | ~10,300 lines |
| Test functions          | 203           |
| Feature packages        | 14            |

## Code samples

Real code from the project, chosen because it is generic. Comments, messages, and parts tied to the project were trimmed.

| File                                          | What it shows                                                         |
| --------------------------------------------- | --------------------------------------------------------------------- |
| [ratelimit.go](samples/platform/ratelimit.go) | Token bucket per client, IPv6 by /64, bounded memory, clean shutdown  |
| [clientip.go](samples/platform/clientip.go)   | Reading the visitor's IP behind a proxy without trusting fake headers |
| [password.go](samples/platform/password.go)   | A channel as a semaphore, so logins can't use up the CPU              |
| [httpjson.go](samples/platform/httpjson.go)   | Strict JSON decoding and one error shape for the whole API            |

Run the tests (Go 1.27):

```bash
cd samples
go test -race -cover ./...
```

## Screenshots

![Courses](screenshots/courses.jpg)

## Contact

Mohamed Ali, Backend Developer (.NET and Go):
[LinkedIn](https://www.linkedin.com/in/mohamed-ali-backend-dev) · [GitHub](https://github.com/Olavenko)

A walkthrough of the full source is available on request.

---

© 2026. All rights reserved. The code samples are published for reading and evaluation only.
