# Localize

Localize is a lightweight, local runtime for JavaScript-based Stremio addons, built with Go and QuickJS.

It allows addons to run directly on your device without requiring a separately hosted addon server.

## Features

- Local JavaScript addon execution.
- Built-in HTTP, HTML, URL and cryptography APIs.

## Getting Started

Run Localize from the project directory:

```sh
go run main.go
```

Addons are stored in:

```text
~/.localize/addons/
```

## Creating an Addon

Create `~/.localize/addons/example/addon.js`:

```javascript
const manifest = {
  id: "example",
  name: "Example Addon",
  version: "1.0.0",
  resources: ["stream"],
  types: ["movie"],
  catalogs: [],
};

async function stream(type, id) {
  return {
    streams: [],
  };
}

export default {
  manifest,
  stream,
};
```

## Addon API

Localize exposes a built-in API through the global `localize` object.

```javascript
const { http, html, url, crypto, log } = localize;
```

| Module   | Description                       |
| -------- | --------------------------------- |
| `http`   | HTTP requests                     |
| `html`   | HTML parsing and CSS selectors    |
| `url`    | URL and query parameter utilities |
| `crypto` | Hashing, HMAC and Base64 encoding |
| `log`    | Logging                           |

## Status

Localize is in early development and currently targets Linux.
Support for other operating systems may be added in the future.

The API is subject to change, and runtime isolation is not yet
hardened for untrusted addons.
