# fahna-study-book

A self-contained Go web server for the OOP 360°, SQL 360°, and Java/Python/Data
Structures 360° e-books. The learning guides are embedded in the compiled
executable, so no static files need to be copied into the runtime image.

The reader includes separate OOP, SQL, and Java/Python/data-structures topic
menus, single-page and two-page layouts, search, per-page bookmarks pinned
beside the reader until marked read, and saved SQL checklist progress.

## Run locally

Start the server (defaults to port 8080):

```sh
go run .
```

In another terminal, check the health endpoint and open the page:

```sh
curl -i http://localhost:8080/health
curl -i http://localhost:8080/
```

The page is also served for unknown paths, which supports SPA-style routes.
Set a different port with `PORT=3000 go run .`. Stop the server with Ctrl+C to
exercise graceful shutdown.

## Build and run the executable

```sh
go build -o fahna-study-book .
./fahna-study-book
```

The build produces a single executable containing the embedded HTML.

## Build and run the Docker image

```sh
docker build -t fahna-study-book .
docker run --rm -p 8080:8080 -e PORT=8080 fahna-study-book
```

In another terminal, verify the container:

```sh
curl -i http://localhost:8080/health
curl -i http://localhost:8080/
```
