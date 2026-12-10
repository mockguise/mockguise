# Stateful Scenarios

- **Status**: `Done` (v0.1.0 — Front 5A)
- **Domain**: Stateful Mocks & Proxy

## Purpose & Behavior
Support WireMock-style multi-step state machines across HTTP requests using named scenarios:

- Every named scenario starts in the default initial state **`Started`** (`core.DefaultScenarioState`).
- A stub can define a `scenario` block with:
  - `name` (required): identifier of the scenario state machine.
  - `requiredState` (optional): state that the scenario must currently be in for the stub to match. When omitted, the stub matches in **any** state.
  - `newState` (optional): state to transition the scenario into after the stub matches and its response is built.
- Static validation (`mockguise validate` / `Loader.Load`) rejects scenarios with an empty `name` or with neither `requiredState` nor `newState` defined.
- Scenario state transitions happen atomically in memory (`storage.MemoryScenarioStore`) after response rendering succeeds, before writing the HTTP response.

## YAML Configuration Examples

### CRUD Resource Lifecycle (`404` -> `201` -> `200`)
```yaml
stubs:
  - id: get-user-missing
    scenario:
      name: user-lifecycle
      requiredState: Started
    request:
      method: GET
      path: /users/1
    response:
      status: 404
      headers:
        Content-Type: application/json
      body: '{"error":"user not found"}'

  - id: create-user
    scenario:
      name: user-lifecycle
      requiredState: Started
      newState: Created
    request:
      method: POST
      path: /users
    response:
      status: 201
      template: true
      headers:
        Content-Type: application/json
        Location: '/users/{{jsonPath .Request.Body "$.id"}}'
      body: '{"id":{{jsonPath .Request.Body "$.id"}},"name":"{{jsonPath .Request.Body "$.name"}}"}'

  - id: get-user-created
    scenario:
      name: user-lifecycle
      requiredState: Created
    request:
      method: GET
      path: /users/1
    response:
      status: 200
      headers:
        Content-Type: application/json
      body: '{"id":1,"name":"Alice"}'
```

### Retry / Circuit-Breaker Recovery (`503` -> `503` -> `200`)
```yaml
stubs:
  - id: attempt-1
    scenario:
      name: upstream-retry
      requiredState: Started
      newState: RetryOnce
    request:
      method: GET
      path: /upstream/data
    response:
      status: 503
      body: '{"error":"temporarily unavailable"}'

  - id: attempt-2
    scenario:
      name: upstream-retry
      requiredState: RetryOnce
      newState: Healthy
    request:
      method: GET
      path: /upstream/data
    response:
      status: 503
      body: '{"error":"still warming up"}'

  - id: attempt-3
    scenario:
      name: upstream-retry
      requiredState: Healthy
    request:
      method: GET
      path: /upstream/data
    response:
      status: 200
      body: '{"status":"ok"}'
```

## Edge Cases & Limitations
- **In-memory persistence**: Scenario states are stored in memory and reset to `Started` whenever the server restarts.
- **State machine vs payload persistence**: Scenarios track state names (`Started`, `Created`, etc.), not arbitrary created entity payloads; combine with `template: true` if dynamic echo or ID generation is needed.
- **Concurrency**: `MemoryScenarioStore` is protected by `sync.RWMutex` and safe for concurrent requests.
