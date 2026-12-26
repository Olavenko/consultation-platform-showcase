# Decisions

A few choices that shaped the project, with what each one costs.

## 1. Standard library instead of a web framework

**Choice:** `net/http` for routing and middleware.
**Gain:** few dependencies, and nothing hidden between the request and the code.
**Cost:** small helpers have to be written and tested, such as [httpjson.go](../samples/platform/httpjson.go).

## 2. Plain SQL instead of an ORM

**Choice:** `pgx` with SQL that lives only in `store.go`, always with parameters.
**Gain:** PostgreSQL features are used directly: composite foreign keys, views, row locks, and bit strings.
**Cost:** a change to a table must be checked in every package that reads it.

## 3. The database decides races

**Choice:** a status change carries the status it expects:

```sql
UPDATE bookings SET status = $1 WHERE id = $2 AND status = $3
```

**Gain:** if two requests arrive together, one wins and the other gets a clear answer.
**Cost:** the caller must handle "zero rows changed" as a real case.

## 4. Dates are compared, not scheduled

**Choice:** a course stage stores the moment it opens, and every read compares it with the clock.
**Gain:** no background job that can fail or run late.
**Cost:** every read must apply the same rule, so the rule lives in one file.

## 5. Watch progress as a bit string

**Choice:** each lesson is 100 parts, stored as `BIT(100)` and merged with `|`:

```sql
SET watched = lp.watched | excluded.watched
```

**Gain:** progress only grows, and two devices at once are safe in one statement.
**Cost:** the numbers come from the browser and can be faked. They control the learning order only, never access to paid content.

## 6. A limit on password hashing

**Choice:** only a few bcrypt operations run at the same time, see [password.go](../samples/platform/password.go).
**Gain:** a burst of logins waits in line, and the pages stay fast on a small server.
**Cost:** a login may wait a little under load.

## 7. Rate limits that fit mobile networks

**Choice:** loose limits per address, plus a separate limit per account on login.
**Gain:** a mobile operator puts many phones behind one address, so real visitors aren't blocked, and password guessing is still slowed down.
**Cost:** the state is in memory, so it works for one server process and a restart clears it.

## 8. One binary

**Choice:** the React build is embedded in the Go program.
**Gain:** a deploy is one file, and the frontend always matches the API.
**Cost:** a text change in the frontend needs a new build of the whole program.
