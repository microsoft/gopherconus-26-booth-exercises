# Conference registration API

Complete the starter service using only the Go standard library.

## Endpoints

- `GET /health` returns `200` with `{"status":"ok"}`.
- `GET /sessions` returns all sessions as a JSON array.
- `GET /sessions/{id}` returns one session, or `404` when it does not exist.
- `POST /sessions/{id}/registrations` accepts `{"attendee":"name"}` and returns
  `201` when registration succeeds.
- `DELETE /sessions/{id}/registrations/{attendee}` returns `204` when a
  registration is removed.

## Behavior

- Reject malformed JSON and blank attendee names with `400`.
- Return `404` for unknown sessions and registrations.
- Return `409` for duplicate registrations or a session at capacity.
- Return errors as JSON in the form `{"error":"message"}`.
- Keep registration state in memory and make it safe for concurrent requests.
- Do not expose or mutate package-level state between server instances.
- Shut the HTTP server down gracefully when the process receives an interrupt.

## Definition of done

- Add focused tests using `net/http/httptest`, including a concurrent
  registration test that proves capacity cannot be exceeded.
- Keep handlers and storage responsibilities easy to understand.
- Document how to run the server, call each endpoint, and run the tests.
- Run `go test -race ./scenario-06` and `go test ./...` successfully.