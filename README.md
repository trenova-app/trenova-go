# Trenova Go SDK

Use Go 1.24 or later. Install with `go get github.com/trenova-app/trenova-go@latest`.

```go
import trenova "github.com/trenova-app/trenova-go"

api, err := trenova.New(trenova.Config{BaseURL: origin, APIKey: key})
if err != nil { return err }
for page, err := range api.Customers.ListPages(ctx, trenova.ListCustomersQuery{Limit: trenova.Ptr(int64(25))}) {
    if err != nil { return err }
    for _, customer := range page.Results { fmt.Println(customer.Name) }
}
shipment, err := api.Shipments.Create(ctx, trenova.ShipmentDraft{Reference: trenova.Ptr("PO-12345")}, "import-12345")
if err != nil { return err }
fmt.Println(shipment.ID)
```

Use `errors.As` with `*trenova.Error` for the HTTP status and problem. Optional fields are pointers. Omit an optional nullable field with nil or send explicit null with `trenova.Ptr((*string)(nil))` for nullable text. Timeout is a duration. A negative retry count disables retries.

## Authentication

Create an API key under **Admin → API keys** in Trenova. Store the token in a secret manager.
Use the gateway origin without a path. The client sends a bearer token over HTTPS.
Keep the key on a trusted server and grant only the permissions your integration needs.

## Development

Run `go test -race ./... && python3 tests/smoke.py` with Python 3.12 and Go 1.24+.
The tests use a local HTTP fixture with a dummy credential. Generated operations and models
come from Trenova's OpenAPI contracts. Update those contracts before regenerating the client.

Use Conventional Commits. Once enabled, Release Please proposes the next version and changelog in a pull
request. Merging that PR creates a GitHub release with a downloadable package.

### Maintainer setup

Configure the repository secret `SDK_RELEASE_TOKEN` with write access to contents,
pull requests and issues for this repository. Alternatively, if GitHub Actions is
allowed to create pull requests, set the repository variable `SDK_USE_GITHUB_TOKEN`
to `true`. Run **SDK release** on main after configuration. Verification runs even
when release credentials are absent.
