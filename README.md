# web_search

Command-line client for a [SearXNG](https://docs.searxng.org/)-compatible search endpoint. It prints results as markdown, JSON, or plain text.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/geraldthewes/web_search/main/install.sh | bash
```

This requires golang (go >= 1.26) on `PATH` and installs the binary to `$(go env GOPATH)/bin`. Make sure that directory is on your `PATH`.

Alternatively:

```bash
go install github.com/geraldthewes/web_search@latest
```

`go install` places the binary in `$(go env GOPATH)/bin`. From a clone, `make install` builds it and copies it to `/usr/local/bin/web_search`.

## Usage

```bash
web_search "What is the capital of France"
web_search -f json "golang channels"
web_search -f text --no-cache "nomad job scheduler"
web_search -n 3 -c news "ceph storage"
echo "kubernetes vs nomad" | web_search
web_search --stats
```

## Search endpoint

The client sends `GET {base}/search?q=<query>&format=json`. Any SearXNG-compatible base URL works.

Set the base URL with `-u` / `--url` or with `SEARXNG_URL`. Those two override discovery.

When neither is set, the client asks Consul (`CONSUL_HTTP_ADDR`, default `http://127.0.0.1:8500`) and otherwise uses a built-in default:

| Mode | Consul key | Fallback |
|------|------------|----------|
| default | `services/searxng-cache/url` | `http://searxng-cache.cluster:9999` |
| `--no-cache` | `services/searxng/url` | `http://searxng.cluster:9999` |

On the cluster that owns those names, the default is a cache in front of SearXNG. The cache is optional. Point `-u` or `SEARXNG_URL` at SearXNG itself, or pass `--no-cache`, to skip it.

`--stats` requests `GET {base}/stats` from the cache. It is not part of SearXNG.

## Agent skill

[`skills/web-search`](skills/web-search/SKILL.md) teaches an agent to search with `web_search` and read pages with [`web_fetch`](https://github.com/geraldthewes/readerlm-litserve#cli-tool). Install it with:

```bash
curl -fsSL https://raw.githubusercontent.com/geraldthewes/web_search/main/install-skill.sh | bash
```

This installs to `~/.agents/skills`, and to `~/.claude/skills` if `~/.claude` exists. For another agent, set `SKILLS_DIR`:

```bash
curl -fsSL https://raw.githubusercontent.com/geraldthewes/web_search/main/install-skill.sh | SKILLS_DIR="$HOME/.hermes/skills" bash
```

It installs only the skill, and warns if either command is missing. The skill uses `CONSUL_HTTP_ADDR` to find both servers and defaults it to `http://consul.service.consul:8500` when unset. `SEARXNG_URL` and `READERLM_URL` override discovery.

## Development

```bash
make test
make lint
```
