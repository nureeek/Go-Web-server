# Generic Concurrent Web Server

## Description

A multithreaded HTTP server in Go with support for generics, background processing, and graceful shutdown.

## Features

### HTTP API

* **POST /data** – add data
* **GET /data** – retrieve all data
* **GET /data/{key}** – retrieve data by key
* **DELETE /data/{key}** – delete data by key
* **GET /stats** – server statistics

### Highlights

* Generic key-value store using Go generics
* Thread-safe access (`sync.Mutex`, `sync.RWMutex`)
* Background worker for monitoring and statistics
* Graceful shutdown on Ctrl+C or termination signal
* Handles concurrent HTTP requests

## Running

```bash
go run main.go
