# bootdev-learn-http-servers

Lessons and homework for the Boot.dev "Learn HTTP Servers" course in Golang, completed on macOS (ARM64).

## Prerequisites

### Postgres Setup

1. Install [Homebrew](https://brew.sh/) for package management
2. Use Homebrew to then install Postgres v15:

    ```shell
    brew install postgresql@15

    # Validate success
    psql --version
    ```

3. Use Homebrew to start the Postgres service:

    ```shell
    brew services start postgresql@15
    ```

4. Connect to the Postgres service (on success, should see "postgres=#"):

    ```shell
    psql postgres
    ```

5. Create the `chirpy` database, connect, and test query (continued from "postgres=#"; on success, should see "chirpy=#"):

    ```shell
    CREATE DATABASE chirpy;
    \c chirpy
    SELECT version();
    ```

    When done, exit via `exit` or `\q`.

6. Copy and populate `.env`; and create the DB connection string:

    ```shell
    cp .env.example .env
    ```

    Then (on macOS, no password needed) set the `DB_URL` to:

    ```plaintext
    export DB_URL="postgres://username:@localhost:5432/chirpy?sslmode=disable"
    ```

    Test the migration string (`exit` or `\q` to quit once validated):

    ```shell
    psql $DB_URL
    ```

### Go and DBMS Setup

1. Download and install [Go 1.27.4 for macOS (ARM64)](https://go.dev/dl/go1.27.4.darwin-arm64.pkg)
2. Download required 3rd party Go modules specified in [`go.mod`](./go.mod):

    ```shell
    go mod download
    ```

3. Use Go 1.27 to install the [Goose](https://github.com/pressly/goose) DBMS:

    ```shell
    go install github.com/pressly/goose/v3/cmd/goose@latest

    # Validate success
    goose -version
    ```

4. Use Goose to run up DB migrations (in [`sql/schema`](./sql/schema/) dir):

    ```shell
    # cd sql/schema if not already
    goose postgres $DATABASE_CONNECTION_STRING up
    ```

    To validate table creation success (then quit via `quit` or `\q`):

    ```shell
    psql $DATABASE_CONNECTION_STRING
    \dt
    ```

5. Use Go 1.27 to install the [SQLC](https://sqlc.dev/) SQL -> Go code gen tool:

    ```shell
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

    # Validate success
    sqlc version
    ```

## Getting Started

1. `go run .` - start the backend server on `localhost` port `8080` (see [`main.go`](./main.go))

### Verify and Format

- `go fmt ./...` to format (write) all source files
- `go vet ./...` to lint (check) all source files

## Tear Down

Keep Go and Homebrew for ongoing learning.

1. `CTRL + C` to stop the backend server

2. Remove the SQLC executable (`go install` puts the SQLC executable in `$(go env GOBIN)`)

    ```shell
    rm "$(go env GOBIN)/sqlc"
    # Or if not found
    rm "$(go env GOPATH)/bin/sqlc"
    ```

3. Use Goose to run `down` migrations (in [`sql/schema`](./sql/schema/) dir)

    ```shell
    goose postgres $DATABASE_CONNECTION_STRING down
    ```

4. Remove the Goose DBSM executable (`go install` puts the goose executable in `$(go env GOBIN)`):

    ```shell
    rm "$(go env GOBIN)/goose"
    # Or if not found
    rm "$(go env GOPATH)/bin/goose"
    ```

5. Use Homebrew to stop the Postgres service:

    ```shell
    brew services stop postgresql@15
    ```

6. Uninstall Postgres v15

    ```shell
    brew uninstall postgresql@15
    ```
