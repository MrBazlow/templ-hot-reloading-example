# Templ-Hot-Reloading-Example

A rough structure for using vite with templ templating in Go with hot reloading for development.

This example uses:

- air for hot reloading the Go server when a change is made to Go files
- vite for hot reloading front-end assets
- templ to codegen Go templates.
- task (instead of a makefile) to orchestrate running the various parts together.

Run `go tool task dev` to start the development environment with hot reloading, the api server will be available at `http://localhost:8080`, the vite server at `http://localhost:5173` and the hot reloading frontend will be available at `http://localhost:4000`.

Is there a better way of doing this? Probably. This is just some experimenting I did to glue these tools together.
