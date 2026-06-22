# Go HTTP Server Learning Notes

This project is a basic Go backend server built with the `net/http` package. It uses simple endpoints and JSON responses to show how a Go web server works.[1][2]

## What this project is

The project starts an HTTP server on port `8080` using `http.ListenAndServe`. Each URL path is connected to a handler function with `http.HandleFunc`, which is how Go maps endpoints to code.[1][3]

## What was learned

### 1. How a Go server starts

The `main()` function starts the server and keeps it running so it can listen for requests on `localhost:8080`.[2][4]

### 2. What an endpoint is

An endpoint is the path part of a URL, such as `/health`, `/hello`, or `/time`. In this project, each endpoint is registered using `http.HandleFunc(pattern, handler)`.[1][3]

### 3. What a request is

A request is the data sent by the client, such as a browser or `curl`, to the server. In each handler, the request is available as `r *http.Request`.[5][6]

### 4. What a response is

A response is what the server sends back to the client. In this project, the response is written using `w http.ResponseWriter`, and the data is returned as JSON.[2][6]

### 5. How handlers work

A handler function contains the logic for one endpoint. For example, `helloHandler` runs when the request path is `/hello`, and it reads query values from the request before sending a response.[1][3]

### 6. How JSON is returned

The helper function `writeJSON` sets the `Content-Type` header to `application/json` and uses `json.NewEncoder(w).Encode(...)` to send structured JSON back to the client.[2][7]

### 7. How query parameters work

The `/hello` endpoint reads a query parameter with `r.URL.Query().Get("name")`. This means a request like `/hello?name=Srikara` changes the response message dynamically.[6][1]

### 8. How time is returned from an API

The `/time` endpoint uses Go's `time` package and formats the current time using `time.RFC3339`, which is a standard format often used in APIs.[2][4]

## Simple flow of the project

1. Run the server with `go run main.go`.
2. The server listens on port `8080`.
3. A client sends a request to an endpoint like `/hello`.
4. Go matches the path to the correct handler.
5. The handler reads the request and sends a JSON response.[1][3][2]

## Example mapping

- `/health` -> health status endpoint.[1]
- `/hello` -> greeting endpoint that can read query input.[1][6]
- `/time` -> current time endpoint.[2]

## Main takeaway

This project teaches the core backend idea that a Go server waits for requests, routes them to the correct handler, reads request data, and sends a response back as JSON.[1][3][2]