# BurstyRouter

[![CI](https://github.com/Lore-Hex/BurstyRouter/actions/workflows/ci.yml/badge.svg)](https://github.com/Lore-Hex/BurstyRouter/actions/workflows/ci.yml)
[![License: Elastic-2.0](https://img.shields.io/badge/License-Elastic--2.0-blue.svg)](LICENSE)

Run your coding agent on your own hardware, and only pay for the cloud when your hardware can't keep up.

```bash
brew install lore-hex/tap/burstyrouter

burstyrouter claude               # Claude Code, your local model first
burstyrouter codex                # Codex, your local model first
burstyrouter claude -cloud=off    # your local model only
burstyrouter doctor               # what works, what doesn't, how to fix it
```

Without Homebrew: `go install github.com/Lore-Hex/BurstyRouter/cmd/burstyrouter@latest`, or [download it](https://github.com/Lore-Hex/BurstyRouter/releases/latest) for Linux or Windows.

BurstyRouter is one address for all your models. It sends each request to Ollama, LM Studio, llama.cpp or vLLM on your machine, and moves it to the cloud when the local model is busy, down, too small for the prompt, or slower than you allow for a streamed answer. To use the cloud, set a [TrustedRouter](https://trustedrouter.com) key, say which cloud model stands in for your local one, and set a daily limit if you like:

```bash
export TRUSTEDROUTER_API_KEY="..."
burstyrouter claude -burst-fallback-model z-ai/glm-5.4 -max-cloud-spend 5
```

## BurstyRouter and AllRouter

They are the same program. The code lives in [AllRouter](https://github.com/Lore-Hex/AllRouter), and each BurstyRouter release uses the AllRouter release of the same version. If you are new here, use AllRouter. If you already use BurstyRouter, its names stay:

| | BurstyRouter | AllRouter |
| --- | --- | --- |
| Command | `burstyrouter` | `allrouter` |
| Settings | `BURSTY_…` | `ALLROUTER_…` |
| Headers | `X-Bursty-Route`, … | `X-AllRouter-Route`, … |
| Block in JSON answers | `"bursty"` | `"allrouter"` |
| Metrics | `bursty_…` | `allrouter_…` |
| Saved totals (unless `XDG_STATE_HOME` or `-state-file` says otherwise) | `~/.bursty` | `~/.allrouter` |
| Backup models set in the dashboard | `~/.config/bursty` | `~/.config/allrouter` |

The [AllRouter guide](https://github.com/Lore-Hex/AllRouter/blob/main/docs/GUIDE.md) covers everything; read `BURSTY_` where it says `ALLROUTER_`. The Grafana dashboard with BurstyRouter's metric names is [here](docs/grafana-dashboard.json).

## Upgrading from an earlier version

The names stay, but much of the program behind them is new. The most important changes are below; the guide describes how it works now.

**With a cloud key set, more requests can go to the cloud than before.** If prompts must stay on your own servers, start it with `-cloud=off`, each `burstyrouter claude` or `codex` too (such a session can start its own copy), or ask for `local/<model>`. BurstyRouter then never sends the request to the cloud, whatever else it says. (Your local address must be the model server itself, not another router that uses a cloud. Ollama's own cloud models, such as `gpt-oss:120b-cloud`, run at Ollama and not on your computer.)

- **Plain Claude names on `/v1/messages`** (such as `claude-sonnet-5-6`) used to try your server first. Now they go to the cloud, or fail without a key, even if your server has a model with that name. `-alias "claude-*=<your model>"` makes your server the first choice again, with the cloud as overflow. An older alias for one exact name still wins over `claude-*`, so correct it in `BURSTY_ALIASES` if its model is gone. If a model's own name on your server starts with `local/`, rename it there. In a request `local/` now always means "only local"; in an alias's target it is dropped, and the request can still go to the cloud.
- **Requests also overflow** when the prompt is too long for the local model, when your server says that it doesn't have the model, and, with `-local-slow-after`, when a streamed answer is late on any API.
- **`/v1/responses` runs locally first**, so Codex can use your own models. Before, only the cloud could answer it.
- **All local servers it finds are used**, and each gets up to `-local-max-concurrency` requests at once. Before, only the first one was used. A model that you add to one of them later can take half a minute of use to be noticed there. Giving `-local-url` twice also means both now, not the last one.
- **Some requests may no longer overflow:** answers that aren't streamed when they are only slow, embeddings under `-burst-fallback-model`, and names that aren't in the cloud's model list. An `-alias` makes the last two overflow. Don't rely on this to keep prompts at home; that takes the rule above.
- **`-cloud=off` and `-cloud=explicit` cover every API that runs a model.** A request that would need the cloud gets status 403. With `explicit`, a request that names a cloud provider in `"provider"` still goes there, unless its `"only"` list has nothing but `local`.
- **The cloud address is now `https://api.trustedrouter.com/v1`** (before: `api.quillrouter.com`). Change it if you set the old one in `BURSTY_TR_BASE_URL` or allow only certain addresses in a firewall.

Who can use it:

- **It listens only on your own computer** (`127.0.0.1:8383`; before, on every network it could reach). To share it, set `BURSTY_LISTEN=:8383` and `BURSTY_TOKEN`. Without a token it won't start on a network.
- **Set `BURSTY_TOKEN` before you open a tunnel** such as ngrok, and for apps that run in a browser: without a token, other websites are refused.
- **Anyone who has the token can change the list of backup models** in the dashboard once the cloud's model list has been read. `-config-file ""` turns saving that list off.

For your scripts:

- **`kill -HUP` stops the program** (unless hangups were already ignored when it started, as under `nohup`). To turn the cloud off and on in a running server, use `kill -USR1` (macOS and Linux). A `burstyrouter claude` or `codex` session ignores it; start those with `-cloud=off`.
- **The daily limit counts every API**, including streamed answers, at the cost TrustedRouter reports. When it is reached, a request that failed locally returns the local error; one that needs the cloud gets status 429.
- **Error statuses and texts are different in places.** For example, errors on `/v1/messages` have Anthropic's form.
- **Token counts:** a streamed chat answer ends with a separate usage event only if the request asks for it (`"stream_options": {"include_usage": true}`), and `input_tokens` on `/v1/messages` no longer includes cached tokens.
- **Addresses are checked at the start.** The cloud addresses need `http://` or `https://` and no `?` or `#`. The requests it passes to your server don't follow redirects.
- **Install as above.** With Homebrew, use the full name `lore-hex/tap/burstyrouter`; the two commands in the old README never worked. `scripts/smoke.sh` is gone; `burstyrouter doctor` checks the setup.

## License

Elastic License 2.0: use, change and share it freely, but don't offer a substantial set of its features to others as a hosted or managed service.
