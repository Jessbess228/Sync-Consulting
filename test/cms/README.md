# CMS tests (Go)

## How to run

```bash
go test ./test/cms/... -v
```

Requires **Go** and **Node** (`npm ci` in repo root).

## Adding a case

Add a row in `booking_validate_test.go` (or `mail_test.go`), then implement the behavior in `cms/bookingValidate.js` or `cms/mail.js`.
