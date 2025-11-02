# Hello World Go HTTP Server

This is a minimal Go app that serves a plain-text "Hello, world!" response at the `/api` endpoint.

Run locally:

```bash
# from repository root
go run main.go
```

Then visit:

- http://localhost:8080/api  -> returns `Hello, world!`
- http://localhost:8080/     -> redirects to `/api`

Or test with curl:

```bash
curl http://localhost:8080/api
# -> Hello, world!
```
