<p align="center">
  <img src="website/logo.png" alt="Localize" width="180">
</p>

<h1 align="center">Localize</h1>

<p align="center">
  A local JavaScript runtime for Stremio addons.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/platform-Linux-black?style=flat-square" alt="Linux">
  <img src="https://img.shields.io/badge/built_with-Go-00ADD8?style=flat-square" alt="Go">
  <img src="https://img.shields.io/badge/runtime-QuickJS-F7DF1E?style=flat-square" alt="QuickJS">
  <img src="https://img.shields.io/badge/license-MIT-green?style=flat-square" alt="MIT">
</p>

<p align="center">
  <a href="website/docs.html">Documentation</a> ·
  <a href="website/cheatsheet.html">API Cheatsheet</a>
</p>

## Overview

Localize is a lightweight runtime for running JavaScript-based
Stremio addons directly on your device.

Built with Go and QuickJS, it eliminates the need for a separately
hosted addon server or a Node.js runtime.

## Features

- Local JavaScript addon execution.
- Built-in HTTP, HTML, URL, cryptography and logging APIs.
- Synchronous and asynchronous resource handlers.
- Configurable memory and execution limits.
- No external JavaScript SDK required.

## Getting Started

Run Localize from the project directory:

```sh
go run main.go
```

The default port is `8000`. To use a different port:

```sh
PORT=8767 go run main.go
```

## Creating an Addon

Addons are stored in `~/.localize/addons/`.

An addon directory has the following structure:

```text
~/.localize/addons/
└── example/
    ├── manifest.json
    └── addon.js
```

The separate `manifest.json` format is still under development.
Currently, the Stremio manifest is exported from `addon.js`.

### Example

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

### Installing in Stremio

With Localize running, install the addon using:

```text
http://localhost:8000/example/manifest.json
```

## Addon Interface

| Handler                    | Response           |
| -------------------------- | ------------------ |
| `catalog(type, id, extra)` | `{ metas: [] }`    |
| `meta(type, id)`           | `{ meta: object }` |
| `stream(type, id)`         | `{ streams: [] }`  |

## Addon API

Localize exposes its built-in API through the global `localize` object.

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

For example, fetching and parsing a webpage:

```javascript
const { http, html, log } = localize;

const response = http.request("https://example.com");
const doc = html.parse(response.body);

log(doc.selectOne("h1").text());
```

See the [API Cheatsheet](website/cheatsheet.html) for the complete
function reference.

## Status

Localize is in early development and currently targets Linux.
Support for other operating systems may be added in the future.

The API is subject to change, and runtime isolation is not yet
hardened for untrusted addons.

## License

Licensed under the [MIT License](LICENSE).
