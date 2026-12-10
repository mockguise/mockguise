# Dynamic Response Templating

- **Status**: `Done` (`v0.1.0` — Front 4B)
- **Domain**: Response & Simulation

## Purpose & Behavior

Dynamic Response Templating allows YAML stub definitions to render response bodies and headers dynamically at request time using Go `text/template` syntax.

- **Opt-in per stub**: Templating is enabled by setting `response.template: true`. When `template` is `false` or omitted, `TemplateBuilder` delegates directly to `StaticBuilder` with zero template parsing overhead.
- **Template context**: Templates receive `.Request` with:
  - `.Request.Method` (`string`)
  - `.Request.Path` (`string`)
  - `.Request.PathSegments` (`[]string`, split on `/` with leading/trailing slashes trimmed; empty slice for `/` or `""`)
  - `.Request.Headers` (`map[string][]string`)
  - `.Request.Query` (`map[string][]string`)
  - `.Request.Body` (`string`)
- **Missing keys**: Executed with `missingkey=zero`, so referencing missing keys in maps evaluates to the zero value rather than failing.
- **Static validation**: `mockguise validate` parses both `response.body` and every value in `response.headers` when `template: true`, reporting syntax errors or unknown helper names with file and line numbers.

---

## YAML Examples

### 1. Echoing Request Attributes, `jsonPath`, `uuid`, and `now`

```yaml
id: create-order
name: Create order with echoed request metadata
request:
  method: POST
  pathPrefix: /v1/orders
response:
  status: 201
  template: true
  headers:
    Content-Type: application/json
    X-Trace-Id: '{{header "X-Request-Id" | default (uuid)}}'
  body: |
    {
      "orderId": "{{uuid}}",
      "createdAt": "{{now}}",
      "tenant": "{{pathSegment 1}}",
      "currency": "{{query "currency" | default "USD"}}",
      "customer": "{{jsonPath .Request.Body "$.customer.name"}}",
      "firstItemSku": "{{jsonPath .Request.Body "$.items.0.sku"}}"
    }
```

### 2. Dynamic `Location` Header & Conditional Logic (`if`/`else`)

```yaml
id: upsert-user
name: Dynamic Location header and conditional role
request:
  method: PUT
  pathPrefix: /users/
response:
  status: 200
  template: true
  headers:
    Content-Type: application/json
    Location: '/users/{{pathSegment 1}}'
  body: |
    {
      "id": "{{pathSegment 1}}",
      "role": "{{if eq (upper (query "admin")) "TRUE"}}admin{{else}}member{{end}}",
      "updatedAtUnix": {{now "unix"}}
    }
```

### 3. Paginated List Response (`range`, `seq`, `queryInt`, `add`, `sub`, `mul`)

```yaml
id: list-items-paginated
name: Paginated list of synthetic items
request:
  method: GET
  path: /items
response:
  status: 200
  template: true
  headers:
    Content-Type: application/json
  body: |
    {{- $page := queryInt "page" 1 -}}
    {{- $size := queryInt "pageSize" 10 -}}
    {{- $start := add (mul (sub $page 1) $size) 1 -}}
    {{- $end := mul $page $size -}}
    {
      "page": {{$page}},
      "pageSize": {{$size}},
      "items": [
        {{- range $i, $id := seq $start $end -}}
        {{- if $i}},{{end}}
        {"id": {{$id}}, "name": "item-{{$id}}"}
        {{- end -}}
      ]
    }
```

---

## Helper Reference

### Request Helpers

| Helper | Signature | Description | Example |
| :--- | :--- | :--- | :--- |
| `pathSegment` | `pathSegment(idx int) string` | Returns the 0-indexed path segment, or `""` if out of range. | `{{pathSegment 1}}` |
| `query` | `query(name string) string` | Returns the first query parameter value for `name`, or `""` if absent. | `{{query "filter"}}` |
| `queryAll` | `queryAll(name string) []string` | Returns all query parameter values for `name`. | `{{range queryAll "tag"}}{{.}}{{end}}` |
| `queryInt` | `queryInt(name string, defaultVal int) int` | Parses the first query value as `int`, or returns `defaultVal` if missing/invalid. | `{{queryInt "page" 1}}` |
| `header` | `header(name string) string` | Case-insensitive header lookup; returns the first value or `""`. | `{{header "X-Request-Id"}}` |
| `jsonPath` | `jsonPath(body, path string) any` | Navigates dot-separated keys and integer array indices (strips optional `$.` or `$`). Returns `""` on invalid JSON, missing key, or out-of-bounds index. | `{{jsonPath .Request.Body "$.items.0.id"}}` |

### Generator Helpers

| Helper | Signature | Description | Example |
| :--- | :--- | :--- | :--- |
| `uuid` | `uuid() string` | Generates a cryptographically random RFC 4122 v4 UUID. | `{{uuid}}` |
| `now` | `now(layout ...string) string` | Current UTC time formatted as RFC 3339 (default), `"unix"` seconds, `"unixMilli"` milliseconds, or any Go time layout. | `{{now "2006-01-02"}}` |
| `randomInt` | `randomInt(minVal, maxVal int) (int, error)` | Generates a cryptographically random integer in `[minVal, maxVal]`. Errors if `minVal > maxVal`. | `{{randomInt 100 999}}` |

### Iteration, Math & String Helpers

| Helper | Signature | Description | Example |
| :--- | :--- | :--- | :--- |
| `seq` | `seq(args ...int) ([]int, error)` | `seq n` produces `[0..n-1]`; `seq start end` produces `[start..end]`. Capped at 10,000 items; errors on negative count, `end < start`, or invalid arity. | `{{range seq 1 5}}{{.}}{{end}}` |
| `add` | `add(nums ...int) int` | Sums all provided integers (`0` if empty). | `{{add 1 2 3}}` |
| `sub` | `sub(a, b int) int` | Subtracts `b` from `a`. | `{{sub 10 3}}` |
| `mul` | `mul(nums ...int) int` | Multiplies all provided integers (`0` if empty). | `{{mul 2 5}}` |
| `default` | `default(fallback, val any) any` | Returns `fallback` when `val` is `nil`, `""`, or `0`; otherwise returns `val`. | `{{query "env" \| default "dev"}}` |
| `lower` | `lower(s string) string` | Converts `s` to lowercase. | `{{lower .Request.Method}}` |
| `upper` | `upper(s string) string` | Converts `s` to uppercase. | `{{upper "ok"}}` |

---

## Edge Cases & Limitations

- **Opt-in (`template: true`)**: Stubs without `template: true` treat `{{...}}` literally.
- **`bodyBase64` incompatibility**: Setting both `template: true` and `bodyBase64` is rejected during both `mockguise validate` and runtime `Build` with `ErrInvalidStub`.
- **`seq` 10,000 item cap**: `seq` rejects ranges or counts exceeding `10000` elements to prevent unbounded memory allocation.
- **`jsonPath` scope**: Supports dot-separated object keys and integer slice indices (with optional leading `$.` or `$`). Wildcards, filters, and recursive descent (`..`) are not part of `jsonPath` in v0.1.0.
- **Validation via `mockguise validate`**: Template syntax and helper names in `response.body` and `response.headers` are statically checked during `Load` and `Validate`, surfacing `ValidationError` with file path and YAML line number.
