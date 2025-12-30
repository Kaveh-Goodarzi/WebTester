# Concurrent Website Status Checker (Go)

A simple Go program that checks the availability of multiple websites **concurrently** using goroutines and a `sync.WaitGroup`.

The program reads a list of URLs from a file, sends HTTP GET requests with a timeout, and reports whether each site is up or down along with the HTTP status code.

---

## Features

- 🚀 Concurrent HTTP requests using goroutines
- ⏱ HTTP client with timeout to prevent hanging requests
- 📄 Reads websites from a text file
- 🧵 Safe synchronization using `sync.WaitGroup`
- 📊 Measures total execution time

---

## Requirements

- Go **1.18+**

---

## Project Structure

```
    /
    ├── main.go
    └── websites.txt
```

---

## `websites.txt` Format

Each line should contain **one valid URL**, like this:

* https://google.com
* https://github.com 


## How It Works

1. Opens `websites.txt`
2. Reads URLs line by line
3. Spawns a goroutine for each website
4. Sends an HTTP GET request with a 5-second timeout
5. Prints:
   - HTTP status code if the site is reachable
   - An error message if the site is unreachable
6. Waits for all goroutines to complete
7. Prints total execution time

---

## Usage

Run the program from the project directory:

```bash
    go run main.go
```

---

## Example Output

```bash
    [200] https://google.com is up
    [200] https://github.com is up
    https://invalid-site.test is down! Error: dial tcp: lookup failed
    total time:  1.132456s
```

