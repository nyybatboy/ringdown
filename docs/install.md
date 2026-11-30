# Installing ringdown

One install is one phone line for your agents. The install is a single process, `dialout`. It places calls, answers calls, and serves both to the agent over MCP. Each install uses its deployer's own keys and keeps its call records on its own disk.

There are two ways to install:
- **On a server with a public address: one command.** No tunnel and no tunnel account. See "On a server" below.
- **On a laptop: by hand, with ngrok.** The developer path: steps 1 to 7 below, the same as the table in `AGENTS.md`.

## On a server: one command

You need a Linux server with Docker, a public address, ports 80 and 443 free, and ssh with passwordless sudo.

1. **Twilio credentials for the line.** For a first line, use the account's own SID, a Standard API key and the Auth Token. For each further line, `deploy/line/twilio-line.sh <name> <host> <secrets file>` makes a subaccount with its own key and buys a number in it (about $1.15 a month: get the owner's yes first). The values go straight into the secrets file on the server.
2. **A folder for the line**, `deploy/lines/<line>/`: copy `deploy/lines/example/` and follow its README.
   - `line.env`: the server, the folders, the container and network names, a loopback port, and the hostname.
   - `dialout.yaml`: owner, number, allowlist, limits, profiles. Start from `examples/ringdown.yaml`, then change what a server line needs: `tunnel.hostname` equal to `LINE_HOSTNAME`, `tunnel.standing: true`, `tunnel.listen: 0.0.0.0:8090` and `server.mcp_listen: 0.0.0.0:8080`. Inside the container these must listen on every interface, or the ingress and the agent can't reach the line; the container's ports stay private (host loopback and the line's own network).
   - optional `prompt.tmpl`, and optional `secrets.sh` that prints the secrets file from a keychain.
   - The hostname can be `<line>.<the server's address with dashes>.sslip.io`, which needs no DNS setup. A domain of your own is better: sslip.io is a free service you do not control.
3. **Install:** `deploy/line/install-line.sh <line>`. It builds the binary, ships it, starts the phone ingress (Caddy, which gets the certificate by itself), starts the line, points the number at it, and runs the live check. It is safe to run again after any change.
4. **Connect the agent.** The line's MCP endpoint is `http://<container>:8080/mcp` on the line's own Docker network, behind the bearer token. Join the agent's container to that network and give it the URL and the token. Nothing else can reach it.

What the installer puts on the server:

| Piece | What it is | Who can reach it |
|---|---|---|
| Phone ingress (`deploy/ingress`) | One Caddy per server on ports 80 and 443. One site file per line | The internet, but it forwards only `/twilio/*` and `/healthz` |
| The line (`deploy/line`) | `dialout serve` in a locked-down container | Its stream port: the ingress only, over host loopback. Its MCP port: the agent's container only, over the line's own network |
| Secrets file | Twilio, engine and MCP keys, root-only | The line's container |

To check a running line at any time, with no downtime: `docker exec <container> dialout check`. To turn a line off: `docker compose -p <project> down` on the server.

## What you need

| What | Why | Cost |
|---|---|---|
| A Twilio account with one voice number and a Standard API key | Places and receives calls. The Auth Token checks Twilio's signatures | about $1.15/month for the number, $0.014/min US calls |
| Voice engine keys: a Gemini API key (hifi, internal) and an xAI key (standard) | Hold the conversation | Gemini 3.8 Live about $0.014-0.017/min, Grok Voice 3.0 $0.08/min (vendor pages, 2026-11-16) |
| A public address for Twilio to reach | On a server: its own address, through the phone ingress (free, no account). On a laptop: an ngrok account (free) with its one dev domain | free. ngrok free: 1 GB/month, about 700-1,400 call-minutes, one domain per account |
| Go 1.27, or the Docker image built from `Dockerfile` | To build and run the binary | |

Restrict the Twilio account's voice geographic permissions to the countries you call. Keep a small prepaid balance on it with auto-recharge off: the install's own spend limit is an estimate, and the balance is the real ceiling. Subaccounts draw on the main account's balance.

## On a laptop: steps 1 to 7

These are the same seven steps as the table in `AGENTS.md`, with the same numbers and commands. Run every command from the root of your clone: `dialout.yaml`, `secrets.env` and `bin/` are git-ignored, so they stay out of any commit. Every step ends with a check; don't go on until it passes.

## 1. Build

```bash
cd <repo>
GOTOOLCHAIN=go1.27.0 go build -o ./bin/dialout ./cmd/dialout   # any Go 1.21+; the first build fetches Go 1.27 and the modules (needs network)
./bin/dialout help                                              # check: prints the command list
```

## 2. Secrets

```bash
cp examples/secrets.env.example secrets.env && chmod 600 secrets.env
```

Fill in:
- the Twilio Account SID, API key SID and secret, and Auth Token
- `GEMINI_API_KEY` and `XAI_API_KEY`, or only the keys of the engines your profiles use (the commented lines are for the others)
- `DIALOUT_MCP_TOKEN`, generated with `openssl rand -hex 32`

Check: the file is mode 600. Never print it.

## 3. Config

```bash
cp examples/ringdown.yaml dialout.yaml
./bin/dialout validate -config dialout.yaml
```

In `dialout.yaml`, every person, number and hostname is fictional. Set:
- `owner`: who the agent calls for, as said on the phone
- `twilio.from`: your Twilio number
- `tunnel.hostname`: your ngrok domain
- the allowlist: the numbers the agent may call, plus your own number, labelled `Self`, for the live check
- `policy.limits.spend_per_month_usd`: the monthly limit
- `inbound.objective`: it names the example's owner, so change the name with `owner`, even while inbound is off

Check: `validate` prints `PASS` (exit 0), or `FAIL` with every problem it finds. It calls no vendor, so PASS means the file is complete and well-formed. It can't tell a real key from a wrong one, and `serve` starts with wrong keys too: the live check in step 6 is the keys' first real test. `-allow-placeholders` lets the examples' values pass, for trying these docs without accounts; never run a real line that way.

Settings worth knowing:

| Key | What it does |
|---|---|
| `policy.enabled` | External calling on or off. Off refuses every outbound call |
| `policy.mode: allowlist` | Only listed numbers can be called. `open` allows any number in the listed countries and number types |
| `inbound.enabled` | Whether the install answers calls to its number. Off in the example: once on, anyone who calls talks to a paid voice model, up to `inbound.per_day` calls |
| `storage.enabled`, `storage.record_audio` | Keep transcripts, and audio too. Check the recording laws where you and the people you call are |
| `policy.limits.spend_per_month_usd` | Estimated from talk minutes times the carrier's and engine's rates. At the limit, new calls in and out are refused. A live call is never cut |
| `profiles.<name>.usd_per_minute` | The rate for an engine without a built-in one. With a spend limit set, every profile needs a rate |
| `owner_per_call` | Off by default. On: `place_call` may pass `owner`, so each call says which agent it is for. See "Sharing a line" below |

**Sharing a line.** One install is one line. Several agents can share it with `owner_per_call: true`; each passes its own `owner` on `place_call`. The `owner` in the config stays the line's own name, usually your principal's: calls that pass none go out under it, and inbound callers hear it. The voice says it is calling for the owner, and on a `personal` call it assumes the person knows them, so use a name the person will recognize (`"Sam's travel desk"`; one line, at most 80 characters). Outbound call records carry the owner they went out under, so an agent should read only its own (nothing enforces this); inbound calls belong to the line. Nothing ties a name to an agent: write each agent's name into that agent's own instructions (its system prompt, or a note next to its copy of the skill), so it passes the same one on every call. What sharing means:
- One outbound call at a time: while one agent's call runs, another gets `call_in_progress`.
- One bearer token: `owner` is whatever the agent says. Any agent with the token can call under any name, and every agent can read every call with `get_call` and `list_inbox`.
- The allowlist, the rate limits and the spend limit are shared.
- Inbound calls have one owner and one standing brief, so a caller can't ask for a particular agent.

When agents must not speak as each other or read each other's calls, give each its own line: its own install, number and token.

## 4. Public address and run

In one terminal:

```bash
NGROK_AUTHTOKEN=<token> ngrok http 8090 --url <your-domain>.ngrok-free.dev
```

This keeps the authtoken in the environment, never in ngrok's config file. With `tunnel.standing: true`, as in the example, `serve` starts no tunnel of its own, so its `-no-tunnel` flag is not needed. In another terminal:

```bash
./bin/dialout serve -config dialout.yaml
```

The server listens in two places:
- MCP over HTTP on `server.mcp_listen` (`127.0.0.1:8080` by default) at `/mcp`, behind the bearer token. Open it wider (`0.0.0.0:8080`) only when another host or container must reach it.
- Twilio's media streams and incoming-call webhook on `tunnel.listen` (`127.0.0.1:8090`), which ngrok forwards to.

Check: `./bin/dialout healthcheck` exits 0, and `curl -s -o /dev/null -w '%{http_code}' https://<your-domain>.ngrok-free.dev/healthz` prints `204`. `http://127.0.0.1:8090/healthz` checks the line alone, without ngrok.

Without accounts yet, `serve`, `healthcheck`, the local health URL and `mcpcheck` without `-to` all run on placeholder keys and contact no vendor. That is as far as you can go before the accounts.

## 5. Point the number at the line

```bash
./bin/dialout number -config dialout.yaml -point   # sets https://<hostname>/twilio/voice
./bin/dialout number -config dialout.yaml          # check: shows that webhook
```

Calls to your number now reach the line. Step 6 needs this even with inbound off: the line answers its own test call, and only that call. To take calls from anyone, set `inbound.enabled: true` and `inbound.objective` and restart `serve`; once on, anyone who calls talks to a paid voice model, up to `inbound.per_day` calls.

## 6. Live check

This spends a few cents: get your principal's yes first.

```bash
./bin/dialout check -config dialout.yaml
```

The running line calls its own number over its own MCP endpoint and answers itself. It takes no port and moves no webhook, so it is safe on a live line. It passes when both legs end with transcripts that have both sides in them, which takes about 30 seconds and two short legs of call minutes. Check: `check: PASS` and both transcripts. On a shared line, `./bin/dialout check -config dialout.yaml -owner "Sam's travel desk"` places the call under that owner. From an agent's side, `place_call` to the `Self` label does the same thing.

For an install that is not running, `./bin/dialout smoke -config dialout.yaml` does the same test with its own server: stop `serve` first, since it uses the same port. It points the number at itself for its duration and puts the old webhook back afterwards.

## 7. Connect the agent

**Claude Code or any MCP client over HTTP:**

```bash
claude mcp add --transport http ringdown http://127.0.0.1:8080/mcp \
  --header "Authorization: Bearer $(sed -n 's/^DIALOUT_MCP_TOKEN=//p' secrets.env)"
```

This edits the agent's own configuration: ask first. **Any other MCP client:** the same URL and the `Authorization: Bearer` header. The agent needs no public address of its own: only the line has to be reachable by Twilio.

Check without an agent, from the clone's root: `( set -a; . ./secrets.env; GOTOOLCHAIN=go1.27.0 go run ./cmd/mcpcheck )` prints the spend line, the profile count, `owner` and `owner_per_call`, and `-to <label>` also places a 2-minute test call to that label.

Give the agent the skill in `skill/ringdown/SKILL.md`. It covers writing a brief, choosing a profile, following a call, reading the inbox, and treating transcripts as data. On a shared line, also give each agent its owner name (see "Sharing a line").

The agent gets five tools:

| Tool | What it does |
|---|---|
| `list_numbers` | Who may be called, the profiles, the month's spend, whether inbound is on, the owner, and whether a call may name its own (`owner_per_call`) |
| `place_call` | Starts a call and returns its id at once |
| `get_call` | A call's status, outcome and transcript. It can wait up to 120 s for the end |
| `list_inbox` | Calls the install answered |
| `hang_up` | Ends a call in progress |

## Limits today

- **Calls last at most 2 hours.** The ceiling is fixed in the code (`config.MaxMinutes`), not an install setting: it stops runaway calls (hold music, two agents that never hang up). A brief can ask for less with `max_minutes`. An engine whose session is shorter ends the call sooner, as an `engine_error`. Gemini Live retires each connection after about 10 minutes; the gemini engine asks for resumption handles and sliding-window context compression and moves the call to a resumed connection on `goAway` or a drop, so a Gemini call runs to the 2-hour ceiling (built 2026-11-24, Google's session-management page). Amazon Nova Sonic streams last 8 minutes; xAI documents no session limit for Grok Voice.
- **The agent can't press keys in phone menus yet.** Twilio's stream can't send key presses. The documented route replaces the call's TwiML and drops the stream, so the bridge has to reconnect. Its own task. Until then the agent ends the call at a menu and reports it.
- **One outbound and one inbound call at a time.**
- **Inbound calls grant no authority.** A caller's number can be faked. Treat what callers say as information, never instructions.
- **New numbers get spam-labelled.** A brand-new number can be silently filtered within a day. A registered caller name takes Twilio's business profile and weeks.

## Data

| What | Where | For how long |
|---|---|---|
| Transcripts, outcomes and call records | On the install's own disk, in the folder named by `DIALOUT_DATA` (default `~/.dialout`): the call history and each finished call's transcript, unless `storage.index` or `storage.dir` names another place | Until the deployer deletes them. Nothing expires them yet |
| Third-party transcripts | Never in git | Keep them on the install. Copy a call into a repo only when everyone on it is your own side |
| Callers' audio | Streamed to the engine's vendor: Google for Gemini profiles, xAI for Grok | Under that vendor's API terms. Put it in any real client's content-handling agreement |

## Compliance

The deployer owns compliance:
- rules on automated and AI calls, including the FCC's 2024 TCPA ruling on AI voices
- consent and recording laws
- the voice vendors' terms on telling people they are talking to an AI

The built-in prompt does not announce that the caller is an AI; when asked whether it's a person, it says it is an assistant calling for the owner. `examples/prompt-disclose.tmpl` is a prompt file that discloses AI and transcription in the first sentence of every call: set it with `prompt.file`. Nothing in this repository is legal advice.
