set shell := ["bash", "-euo", "pipefail", "-c"]

apps := "auth cal eml fin sklcreds"
shared_go := "./internal/... ./cmd/... ./tools/..."

[doc("Single sign-on service recipes: just auth <recipe>")]
mod auth 'apps/auth'

[doc("Calendar app recipes: just cal <recipe>")]
mod cal 'apps/cal'

[doc("Email app recipes: just eml <recipe>")]
mod eml 'apps/eml'

[doc("Finance app recipes: just fin <recipe>")]
mod fin 'apps/fin'

[doc("School login app recipes: just sklcreds <recipe>")]
mod sklcreds 'apps/sklcreds'

[doc("List recipes")]
default:
    @just --list

[doc("Install Go modules and JS dependencies")]
install:
    go mod download
    pnpm install

[doc("Generate openapi.json and TypeScript API types for every app")]
gen:
    for app in {{ apps }}; do just "$app" gen; done

[doc("Lint everything, or one app and shared code")]
lint app="": (lint-go app) (lint-js app)

[doc("Lint Go (golangci-lint on everything or one app and shared code) with the no-comments, secret handling and Bcc header checks")]
lint-go app="":
    golangci-lint run {{ if app == "" { "./..." } else { "./apps" / app / "... " + shared_go } }}
    go run ./tools/nocomments .
    go run ./tools/secretguard .
    go run ./tools/bccguard ./apps/eml

[doc("Typecheck, oxlint and oxfmt --check every JS package, or one app and the packages it uses")]
lint-js app="": gen
    pnpm {{ if app == "" { "--recursive" } else { "--filter '{apps/" + app + "/js}...'" } }} run check

[doc("Check Go formatting without changing files")]
fmt-check-go app="":
    golangci-lint fmt --diff {{ if app == "" { "./..." } else { "./apps" / app / "... " + shared_go } }}

[doc("Apply lint autofixes")]
fix:
    golangci-lint run --fix ./...
    pnpm --recursive run lint:fix

[doc("Format Go (gofumpt, goimports) and JS (oxfmt)")]
fmt:
    golangci-lint fmt ./...
    pnpm --recursive run fmt

[doc("Run Go unit tests for everything, or one app and shared code")]
test app="":
    go test -race {{ if app == "" { "./..." } else { "./apps" / app / "... " + shared_go } }}

[doc("Run Go unit tests with a coverage report")]
cover:
    go test -race -coverprofile=coverage.out ./...
    go tool cover -func=coverage.out

[doc("Build the seed command into bin/seed")]
build-seed:
    go build -o bin/seed ./cmd/seed

[doc("Show outdated Go and JS dependencies")]
outdated:
    go list -u -m all
    pnpm --recursive outdated
