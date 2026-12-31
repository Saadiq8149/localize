<img src="website/public/logo.png" alt="Localize" width="180">

# Localize

Localize is a lightweight, local runtime for JavaScript-based Stremio addons, built with Go and QuickJS.

## Features

- Local JavaScript addon execution.
- Built-in HTTP, HTML, URL, cryptography and logging APIs.
- Configurable memory and execution limits.

## Getting Started

Run Localize from the project directory:

```bash
go run main.go
```

The default port is `8000`. To use a different port:

```bash
PORT=8767 go run main.go
```

## Creating an Addon

Addons are stored in `~/.localize/addons/`.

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

## Roadmap

<details>
<summary>View development TODO</summary>

- [ ] Localize CLI for developers
  - [ ] Client-side addon verification
  - [ ] Verify that `manifest.json` and `addon.js` exist
  - [ ] Validate manifest format and addon exports
  - [ ] Generate and store a unique addon publishing key

- [ ] Registry server with SQLite
  - [ ] Set up SQLite database schema
  - [ ] Store addon manifests in SQLite
  - [ ] Implement addon listing and fetching
  - [ ] Automatically publish addon code to the `localize-addons` repository
  - [ ] Support addon deletion and updates using publishing keys

- [ ] Localize web UI for users
  - [ ] Build a clean addon marketplace UI
  - [ ] Implement Stremio account login
  - [ ] Support one-click Stremio addon installation
  - [ ] Support downloading and removing addons
  - [ ] Support addon updates

</details>

## Status

Localize is in early development and currently targets Linux.
Support for other operating systems may be added in the future.

The API is subject to change, and runtime isolation is not yet hardened for untrusted addons.

## License

Licensed under the [MIT License](LICENSE).
