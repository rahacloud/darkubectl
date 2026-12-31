<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
    <img src="assets/banner.svg" alt="darkubectl — kubectl-like access to the Hamravesh Darkube platform" width="860">
  </picture>
</div>

<div align="center">

[![CI](https://github.com/rahacloud/darkubectl/actions/workflows/ci.yml/badge.svg)](https://github.com/rahacloud/darkubectl/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/rahacloud/darkubectl?logo=github&color=D6336C)](https://github.com/rahacloud/darkubectl/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/rahacloud/darkubectl.svg)](https://pkg.go.dev/github.com/rahacloud/darkubectl)
[![Downloads](https://img.shields.io/github/downloads/rahacloud/darkubectl/total?logo=github&color=228BE6)](https://github.com/rahacloud/darkubectl/releases)
[![License](https://img.shields.io/badge/license-GPLv3-blue.svg)](LICENSE)

**Your [Darkube](https://hamravesh.com/darkube) apps, from the terminal.** List, inspect, tail, shell into and create apps on the Hamravesh platform — without opening the console.

</div>

## Why

Darkube is a good PaaS with one gap: everything runs through the web console. There is no `kubectl` for it, no way to grep a log, no way to script a deploy check, no way to see that a deleted app left its Helm release running in your cluster.

`darkubectl` is that missing CLI. It speaks the Hamravesh API (`https://api.hamravesh.com`) and its websockets directly, so the mental model is the one you already have: **tenant** = organization, **namespace** = project, **app** = workload.

```sh
darkubectl get apps -o wide          # instead of five clicks
darkubectl logs app api -f           # instead of the log panel
darkubectl terminal app api          # instead of the web terminal
darkubectl get orphans               # something the console cannot tell you at all
```

## Highlights

| | |
| --- | --- |
| 🔎 **Familiar verbs** | `get`, `describe`, `logs`, `exec`, `create`, `delete` — the kubectl muscle memory carries over. |
| 🧭 **Real terminals** | `terminal app <name>` opens an interactive shell over the exec websocket, resize and all. `exec` runs one-off commands. |
| 📜 **Logs that pipe** | `logs -f` to follow, `--previous` for the container that just crashed, `--timestamps` for correlation. |
| 🚀 **Deploys that wait** | `set image` changes the running image and `--wait` follows the rollout pod by pod, so a pipeline fails on a crash-looping release instead of passing because the old pod is still up. `rollout restart` and `rollout status` round it out. |
| 📄 **Apps as files** | `get apps -o spec` exports apps as YAML and `apply -f` makes apps match it — create what is missing, edit what differs, show the diff first. Round-tripped against 79 live apps with no drift. |
| 🔌 **Tunnels, not exposure** | `tunnel up` runs a [chisel](https://github.com/jpillora/chisel) server as an app and `tunnel connect` forwards local ports through it, so you can reach a ClusterIP database from a laptop without a public LoadBalancer and without cluster credentials. The client is built in, and `connect --host … --auth …` works for someone with no Darkube account at all. |
| 👻 **Orphan detection** | `get orphans` reconciles your tenant against a live cluster and finds the Helm releases Darkube left behind on delete. Nothing else surfaces these. |
| 📂 **Files in and out** | `cp` copies files and directories to and from a pod over the exec terminal, with nothing to install on either side. |
| 🎨 **Readable output** | Colorized tables and a `describe -i` interactive viewer with search, degrading to plain text the moment you pipe it. |
| 🤖 **Scriptable** | `-o json`, `-o yaml`, `-o name` on everything, config via flags, env or file, and `get deploy-token` to wire a CI pipeline without the console. |
| 🧠 **Agent-ready** | Non-interactive, JSON-emitting and credentialed from the environment, so a coding agent can run it as a tool and manage Darkube for you. |
| 🔐 **Two auth modes** | An account API key for scripting, or a full 2FA Console login (TOTP) for terminals and app creation. |
| 📦 **One static binary** | Go, no client-go, no runtime deps. Linux, macOS and Windows on amd64 and arm64. |

Namespaces are here too: `create namespace <name> --cluster <name|id>` and `delete namespace <name|id>`. Both need a Console JWT rather than an account key, which is why they live in the CLI and not in a curl one-liner. Two rules the API will not tell you: the name **must start with the tenant slug** (`acme` can create `acme-production`, never `production`), and every rejection — bad prefix, bad charset, bad length — comes back as the same opaque `400 نام انتخاب شده درست نیست`. The prefix is checked locally so the error names the rule. Delete refuses while a namespace still holds apps; the API does not check, and deleting a populated project takes its workloads with it.

## Install

**Homebrew** (macOS):

```sh
brew install rahacloud/tap/darkubectl
```

**AUR** (Arch Linux):

```sh
yay -S darkubectl-bin  # the prebuilt release binary
yay -S darkubectl      # the release, built from source
yay -S darkubectl-git  # the main branch, built from source
```

**Go**:

```sh
go install github.com/rahacloud/darkubectl@latest
```

**Binaries** — grab a tarball for your platform from the [latest release](https://github.com/rahacloud/darkubectl/releases/latest):

```sh
curl -sSfL https://github.com/rahacloud/darkubectl/releases/latest/download/darkubectl_$(curl -s https://api.github.com/repos/rahacloud/darkubectl/releases/latest | grep -o '"tag_name": "v[^"]*' | cut -d'v' -f2)_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/').tar.gz | tar xz darkubectl
sudo install darkubectl /usr/local/bin/
```

**From source**:

```sh
git clone https://github.com/rahacloud/darkubectl && cd darkubectl && go build -o darkubectl .
```

**Shell completion** is installed by the Homebrew and AUR packages. Otherwise, load it from the binary — it completes commands, flags, and app names:

```sh
source <(darkubectl completion bash)     # or: zsh, fish, pwsh
```

## Quickstart

```sh
darkubectl config use-tenant <org-slug>     # e.g. rahacloud
darkubectl config set-token <your-api-key>  # from the Darkube console
darkubectl get apps
```

That covers everything read-only. For pod terminals and app creation, add a Console login:

```sh
darkubectl login                            # email + password + TOTP
darkubectl terminal app <name>
```

### Preview the TUI safely

Try the experimental app browser with the fictional YAML profile. Fixture mode does not read credentials or connect to Darkube:

```sh
go run . tui --mock-file demo/mock-profile.yaml
```

The fixture includes the `hamravesh` and `rahacloud` tenants, apps in different namespaces and states, and app-scoped logs and resource snapshots. The TUI mock also serves stable generated ticket, notification, certificate, and build timestamps so recordings are repeatable.

Mock profiles are a single YAML document with `version: 1`, using either a top-level `tenant` and its resources or a `tenants` list with resources under each tenant. Apps require a unique ID, name, namespace and an explicit nonnegative `replicas` value; zero is valid. Optional data includes namespaces, alerts, registries, databases, pods, logs, usage and history. See [`demo/mock-profile.yaml`](demo/mock-profile.yaml) for an example and [`mock_profile.go`](internal/tui/browser/mock_profile.go) for supported fields. Unknown fields are rejected; the file is limited to 1 MiB and 1,000 apps. Changes in mock mode last only for the current session.

Record the offline TUI with VHS from the repository root:

```sh
vhs demo/tui-mock.tape   # writes assets/tui-mock.gif
```

The tape runs only `darkubectl tui --mock-file`; it does not use the configured tenant or credentials.
Use `[` and `]` to move between Summary, Usage, Scaling, and Logs for the selected app. Logs starts by following current logs with a 100-entry tail, local timestamps, and line wrapping enabled; press `f` to pause or resume following. Press `p` to switch between Current and Previous container logs, `t` to choose a pod and container, or `v`/`V` to cycle pods. Press `z` to switch between local time and UTC, `w` to toggle wrapping, `+`/`-` to adjust the tail by 50 entries (50–1,000), `c` to copy the retained logs, or `m` to maximize and restore the Logs pane. Pod and container appear together; aligned controls use two rows, with Follow showing only whether following is on or paused. Use Shift+drag to select visible log text in the terminal. Structured JSON entries show level, logger, message, and nested fields in dotted form; plain text logs remain plain text. Search retained entries with `/`, move between matches with `n` and `N`, and refresh with `r`. Live mode keeps write operations disabled by default. `darkubectl tui --allow-writes` enables the pod terminal, app restart and delete, environment/domain/port/resource and CI/CD edits, build actions, ticket creation and replies, and registry deletion. Restart requires confirmation; Delete requires typing the exact app name before a separate Delete activation. Without the flag, write attempts are rejected with a relaunch hint. Mock mode simulates changes in memory and never edits the YAML file. The TUI remains unavailable through MCP, including when write actions are enabled.

Secret environment values, deploy tokens, and CI/CD build arguments stay masked by default. Use `darkubectl tui --allow-secrets` to reveal or copy them; `--allow-writes` also enables secret access. The same secret-access flags apply to mock mode. Plain environment variables, logs, build output, and other app data may still contain sensitive information.

## Let an AI agent run it

Darkube has no MCP server and no CLI of its own, which leaves an agent with nothing to hold. `darkubectl` closes that gap twice over: it is one static binary, every subcommand is non-interactive, every read speaks JSON, and credentials come from the environment — the four properties a coding agent (Claude Code, Codex, Cursor, or anything that can run a shell) needs to use a tool unattended — and `darkubectl mcp` serves the same commands over the [Model Context Protocol](#over-mcp) to clients that have no shell at all. Give it the binary and it can answer "is anything unhealthy in talaland-dev?" or "why did the api pod restart last night?" without a human opening the console.

```sh
export DARKUBE_TOKEN=<api-key> DARKUBE_ORG=<org-slug>

darkubectl get apps -o json | jq -r '.[] | select(.state.text != "Healthy") | "\(.namespace.name)/\(.name): \(.state.text)"'
darkubectl logs app api --previous --tail 200      # what the container said before it died
darkubectl get orphans --context <ctx>             # releases left behind by deletes
```

A few lines in your `CLAUDE.md` or `AGENTS.md` are usually enough to teach an agent the tool:

> Our apps run on Darkube. Use `darkubectl get apps -o json` to inspect state, `darkubectl describe app <name> -o yaml` for configuration, and `darkubectl logs app <name> --tail 200` to read logs. Run `darkubectl get orphans` before recreating an app whose name is taken. Never run `delete` and never pass `-y`.

Set up supported agent clients with the interactive wizard, or pass options for automation. The command can configure MCP, install the `darkubectl` skill, and add managed instructions at project or global scope; MCP access is read-only unless write access is explicitly enabled.

```sh
darkubectl agent setup
darkubectl agent setup --client codex --client claude --scope project --mcp --skill --instructions --yes
```

A client started from a launcher rather than your shell may not have `darkubectl` on its `PATH`; add `--absolute-path` to write this binary's full path into the MCP entry instead of the bare name. `agent setup` itself cannot be run through the MCP server: it edits the access the server was started with.

**Give the agent an API key rather than a Console login.** The Api-key cannot open pod terminals or create apps, which bounds an agent's blast radius to reads. Keep `delete` out of its reach: the deletion is asynchronous and routinely orphans the Helm release, and no flag in the API can undo that — see [Orphaned releases](#orphaned-releases).

### Over MCP

`darkubectl mcp` is an MCP server on stdin/stdout. Register it once and any MCP client — Claude Code, Claude Desktop, Cursor, Codex — can list apps, read pods, logs, domains, builds, usage and tickets in plain tool calls:

```sh
claude mcp add darkube -- darkubectl mcp                                   # reads only
claude mcp add darkube-acme -- darkubectl --org acme mcp --allow-writes   # one tenant, writes allowed
```

```json
{ "mcpServers": { "darkube": { "command": "darkubectl", "args": ["mcp"] } } }
```

It exposes a `darkubectl` tool that takes any command line as an argument list, and typed tools with their own schemas over most of the platform: apps (`list_apps`, `describe_app`, `get_app_spec`, `get_pods`, `app_logs`, `get_app_env`, `get_domains`, `get_manifests`, `get_suggestions`, `app_history`, `rollout_status`), usage and monitoring (`app_usage`, `tenant_usage`, `list_alerts`, `list_notifications`), builds and the registry (`list_builds`, `build_logs`, `list_registries`, `registry_images`, `registry_tags`), data and other products (`list_disks`, `list_databases`, `list_services`, `list_storage`, `list_certificates`), managed Kubernetes (`list_clusters`, `describe_cluster`, `list_etcd_backups`, `get_api_whitelist`, and with `--allow-secrets` `download_kubeconfig`, which writes the file and never returns its contents), the tenant (`whoami`, `list_namespaces`, `list_members`, `list_invitations`, `list_plans`, `get_balance`, `list_invoices`) and support (`list_tickets`, `view_ticket`). With `--allow-writes` it adds `scale_app`, `restart_app`, `set_image`, `set_env`, `set_domains`, `set_probes`, `autoscale_app`, `set_resources`, `add_api_whitelist`, `remove_api_whitelist` and `reply_ticket`; each takes `dryRun` where the command does, and is sent with `--yes`. Every typed tool takes an optional `tenant`. The server's instructions list every command with its access level, generated from the command tree. Each call runs as a child process of the same binary with this machine's config, so log in (or set `DARKUBE_TOKEN`) first; `--org`, `--config`, `--token` and `--base-url` given before `mcp` apply to every call, and a call may pick another tenant with `tenant` but never another credential.

What a call may do is decided on the command it resolves to, aliases and all. By default only reads run. Anything that prints a secret — `get deploy-token`, `get ci-config`, `get env --show-secrets`, `registry password`, and `api GET`, since a raw GET can reach the vault — needs `--allow-secrets`. Anything that changes state needs `--allow-writes`, and a command that prompts still needs `--yes` in its arguments, because the child has no stdin and a prompt reads that as "no". A command not explicitly listed as a read counts as a write, so a new command is refused until someone classifies it. `terminal`, `login`, `tunnel connect`, `config` edits, `get pods -w`, `logs -f` and `describe -i` are always refused, because they need a terminal or never return. Each call is capped by `--timeout` (2m by default), and its output by 256 KiB.

## Authentication

Almost every request is scoped to an active **tenant** (organization) via the `X-Organization: <tenant-slug>` header, and carries one of two credentials:

- an **account API key** — `Authorization: Api-key <token>`; or
- a **Console JWT** from `darkubectl login` — `Authorization: Bearer <jwt>`.

Either credential drives the whole REST API. The Api-key is the simplest for scripting; a login is required additionally for the **terminal/exec** websocket (the Api-key cannot open it). If both are configured, the Api-key is used for REST and the JWT for the terminal.

Three commands need no tenant at all, because the endpoints behind them are account-wide rather than tenant-scoped: `whoami` (the account and its organizations), `get notifications` (a feed that spans every organization) and `get plans` (a global catalogue). That is what makes the first run work — `whoami` is how you find out which tenant slugs exist before selecting one. Everything else fails fast with `no tenant selected` rather than sending a request the API would answer with `403 permission_denied`.

Config is stored at `~/.darkube/config.yaml` (override with `$DARKUBE_CONFIG`), written `0600`. Values can also be supplied via environment or flags, which take precedence:

| Setting  | Flag         | Environment        | Config key       |
| -------- | ------------ | ------------------ | ---------------- |
| Token    | `--token`    | `DARKUBE_TOKEN`    | `token`          |
| Tenant   | `--org`/`-n` | `DARKUBE_ORG`      | `current-tenant` |
| Base URL | `--base-url` | `DARKUBE_BASE_URL` | `base-url`       |
| Config   | `--config`   | `DARKUBE_CONFIG`   | —                |

A value from the environment is never written to the config file.

### Where the credentials are kept

By default the API key, the refresh token and the tunnel credentials are plain text in the config file. `darkubectl config use-store` moves them to a key store of the operating system and leaves only the other settings in the file:

```sh
darkubectl config use-store keyring   # macOS Keychain, Linux desktop keyring, Windows Credential Manager
darkubectl config use-store kernel    # a Linux server without a desktop
darkubectl config use-store file      # back to the config file
```

`kernel` is the user keyring of the Linux kernel. It needs no passphrase and writes nothing to disk. The credentials survive a logout but not a reboot, so run `darkubectl login` (or `config set-token`) again after one; a tunnel credential comes back with `get env --show-secrets` on the tunnel app. A container usually blocks this keyring.

No store protects the credentials from a program that runs as your user, or from root. The choice is saved as `secret-store` in the config file, and there is no environment variable for it.

## Usage

```sh
# Tenants (organizations)
darkubectl whoami                      # no tenant needed: the account, its tenants, their numeric ids
darkubectl get tenants                 # the tenants in the local config
darkubectl config use-tenant talaland

# Apps
darkubectl get apps                    # table
darkubectl get apps -o wide            # + type, cluster, RAM, CPU, domain, id
darkubectl get apps --managed          # only managed services (Redis, Postgres, Grafana, …)
darkubectl get apps --type redisnew    # only apps with this creation_method
darkubectl get apps -o json
darkubectl describe app <name|id>      # colorized key/value view
darkubectl describe app <name|id> -i   # interactive: scroll + / search
darkubectl describe app <name|id> -o yaml

# Other resources
darkubectl get namespaces              # projects (derived from apps)
darkubectl get certificates
darkubectl get plans                   # no tenant needed: the plan catalogue is global
darkubectl get disks                   # every persistent disk and the app it belongs to
darkubectl get disks --orphaned        # disks no app accounts for: a deleted app's disk stays billed
darkubectl get databases               # managed databases (DBaaS), which `get apps` does not list
darkubectl get services                # marketplace services (Jira, Rocket.Chat, n8n, …)
darkubectl get suggestions <name|id>   # the platform's configuration advice for an app
darkubectl get balance                 # cash and gift wallets
darkubectl get invoices                # monthly invoices; the current one is pending
darkubectl get members                 # the tenant's members and their roles
darkubectl get invitations             # pending invitations; --all for every tenant of the account
darkubectl get invitations --received  # invitations other tenants sent to this account
darkubectl create invitation dev@example.com   # emails a link that joins the tenant
darkubectl join talano                 # accept a received invitation (or pass the email's link)
darkubectl get apikeys                 # no tenant needed: the account's API keys
darkubectl create apikey ci-pipeline   # prints the key once; the platform sets a two-year expiry
darkubectl delete apikey ci-pipeline

# App configuration
darkubectl get env <name|id>           # environment variables (secrets by name; --show-secrets for values)
darkubectl get env <name|id> --live    # does every running pod have what the platform stores? (hashes, no values)
darkubectl get domains <name|id>       # custom domains, DNS status, the platform's certificate, the CNAME target
darkubectl get domains <name|id> --tls # + the certificate each host actually serves
darkubectl get manifests <name|id>     # the Kubernetes objects the platform renders (--kind Ingress)
darkubectl get permissions <name|id>   # which members can view, change, delete it
darkubectl set permissions <name|id> dev@example.com --grant view   # or --revoke change, --none

# Notifications and monitoring
darkubectl get notifications           # no tenant needed: account feed, spans every tenant
darkubectl get notifications --unread
darkubectl get alerts                  # monitoring alerts for the current tenant
darkubectl get alerts --firing         # only what has not resolved
darkubectl get alerts --app n8n        # only alerts raised against one app or service

# Support tickets (the console's پشتیبانی page), for the current tenant
darkubectl ticket list                 # your tickets; --status open, --org-wide for every member's
darkubectl ticket view 33421           # the ticket and its thread, staff replies marked
darkubectl ticket types                # request types to file under
darkubectl ticket create --type darkube --summary 'Pod stuck in Pending' -f details.md --attach trace.log
darkubectl ticket reply 33421 -m 'Thanks, that fixed it.'
darkubectl ticket close 33421
darkubectl ticket rate 33421 5 --comment 'fast and clear'
darkubectl ticket download 9001        # an attachment id from `ticket view`

# Managed Kubernetes (Hamravesh KaaS), for the current tenant
darkubectl get clusters                          # status, version, API server host, ingress IP (-o wide: firewall IP, c-number)
darkubectl describe cluster <cluster>            # node pools, nodes, API whitelist, version, newest etcd backups
darkubectl kaas backups <cluster>                # etcd backups, newest first; warns when the newest success is over a day old
darkubectl kaas whitelist get <cluster>          # who may reach the API server
darkubectl kaas whitelist add <cluster> 203.0.113.7          # a bare IP is a /32; already present writes nothing
darkubectl kaas whitelist remove <cluster> 203.0.113.7       # --dry-run to see the change first
darkubectl kaas whitelist set <cluster> 198.51.100.0/24 203.0.113.7   # replaces the whole list
darkubectl kaas kubeconfig <cluster> -f ~/.kube/c216.yaml    # admin kubeconfig, written 0600; --force to overwrite
darkubectl kaas rotate-kubeconfig <cluster>      # invalidates every existing copy (unverified; asks for the name)

# Change history, builds and usage
darkubectl rollout history <name|id>             # who changed the app, when, which fields (last 7 days)
darkubectl rollout history <name|id> --since 30d --details   # with each field's old and new value
darkubectl get builds <name|id>                  # a git-backed app's builds, newest first
darkubectl build logs <name|id> [BUILD] -f       # the latest build's log, followed to the end
darkubectl build start <name|id> -f              # build the branch head and deploy it
darkubectl build retry <name|id> BUILD
darkubectl build stop <name|id> BUILD
darkubectl top app <name|id>                     # per pod: CPU, throttling, memory vs ram_limit, network
darkubectl top apps --sort-by memory             # every app in the tenant, busiest first

# Container registry (registry.hamdocker.ir)
darkubectl registry list                         # registries, push prefix, username, storage used
darkubectl registry images                       # image repositories
darkubectl registry tags my-api                  # manifests with their tags, newest first
darkubectl registry prune my-api --keep 10 --dry-run   # never deletes a tag an app is running
darkubectl registry delete my-api:old-tag        # or my-api@sha256:… for a manifest, or my-api for all
darkubectl registry password | docker login registry.hamdocker.ir -u <user> --password-stdin
darkubectl registry gc set --keep-count 20       # a retention rule the platform enforces itself

# Object storage (S3). Key changes, bucket deletion and visibility ask for your two-factor code
darkubectl storage list                                             # storages, S3 endpoint, buckets, keys
darkubectl storage bucket create acme-media --storage "Tehran - Asiatech"
darkubectl storage bucket public acme-media                         # or: private
darkubectl storage key create media-rw --bucket acme-media --action Read,Write,List   # prints AWS_* once
darkubectl storage key grant media-rw --bucket acme-backups         # grants only grow; to narrow, recreate
darkubectl storage key rotate media-rw                              # a new pair under the same name
darkubectl storage key delete media-rw
darkubectl storage bucket delete acme-media                         # and every object in it

# CI credentials — the pair `darkube deploy` needs in a pipeline
darkubectl get deploy-token <name|id>          # app id + trigger deploy token
darkubectl get deploy-token <name|id> -o name  # the bare token, for a CI variable
darkubectl get ci-config <name|id>             # the .gitlab-ci.yml jobs the console generates (--for github|curl|env)
darkubectl deploy --app-id $ID --deploy-token $TOKEN --tag $SHA   # deploy from CI with no login or config

# Reconcile Darkube against a cluster (needs kubectl on PATH)
darkubectl get orphans                                  # every namespace in the current context
darkubectl get orphans --context <ctx> --namespace <ns>

# Mutations (all prompt for confirmation; pass -y to skip)
darkubectl scale app <name|id> --replicas 3
darkubectl set env <name|id> LOG_LEVEL=debug PORT=8080
darkubectl set env <name|id> --remove LOG_LEVEL
darkubectl set env <name|id> --secret DB_PASSWORD=s3cret   # a secret variable, kept across deploys
darkubectl set env <name|id> --secret --from-plain DB_URL   # move a plain variable into the vault in one write
darkubectl set env <name|id> --secret DB_URL=new --wait     # then prove the new pods' process has the new value
darkubectl api GET /api/v1/darkube/plans/     # one raw authenticated request, like kubectl get --raw
darkubectl set domain <name|id> --add api.example.com      # a domain you own
darkubectl set domain <name|id> --remove old.example.com
darkubectl set subdomain <name|id> my-api                  # -> my-api.darkube.app, with a cert
darkubectl set subdomain <name|id> --remove
darkubectl set svc-type <name|id> LoadBalancer            # expose it; ports are preserved
darkubectl set svc-type <name|id> ClusterIP --dry-run    # show the diff, send nothing
darkubectl set disk <name|id> --size 40                   # grow only; re-read to confirm it took
darkubectl set image <name|id> registry.hamdocker.ir/acme/api:1.4.2 --wait   # deploy, and follow it
darkubectl set command <name|id> --command "/bin/sh -c" --args 'cd /app && exec ./worker'
darkubectl set probe <name|id> --readiness /healthz --liveness /livez   # Darkube's fixed timing: 5s delay, every 1s
darkubectl set probe <name|id> --liveness /healthz --initial-delay 60s --period 15s --timeout 5s --failure-threshold 4
darkubectl set probe <name|id> --liveness-exec 'celery inspect ping' --initial-delay 2m --period 1m --timeout 20s
darkubectl set resources <name|id> --plan 2                    # or a dynamic plan with --memory/--cpu
darkubectl autoscale app <name|id> --min 2 --max 6 --cpu-percent 70
darkubectl autoscale app <name|id> --disable
darkubectl patch app <name|id> -p '{"redirect_SSL": true}'
darkubectl patch app <name|id> -p '{"replicas": 3}' --dry-run   # show the diff, send nothing
darkubectl delete app <name|id>

# Block until a deploy has actually landed, instead of sleeping and hoping
darkubectl rollout restart <name|id> --wait     # new pods, old ones gone, all ready
darkubectl rollout status <name|id> --timeout 10m
darkubectl wait app <name|id> --for ready --timeout 10m
darkubectl wait app <name|id> --for deleted

# Apps as files: export, commit, apply
darkubectl get apps --namespace prod -o spec > prod.yaml
darkubectl apply -f prod.yaml --dry-run         # the diff, per app
darkubectl apply -f prod.yaml                   # create what is missing, edit what differs

# Reach a ClusterIP service from your laptop, without exposing it (the chisel
# client is built in, and the server side installs nothing)
darkubectl tunnel up --namespace talaland-dev --subdomain tld-tunnel
darkubectl tunnel connect 1433:mssql-dev.talaland-dev.svc:1433 5432:postgres-dev.talaland-dev.svc:5432
darkubectl tunnel down

# Create an app from a Docker image (needs a JWT login; see below)
darkubectl get plans                       # pick a plan (NAME column → --plan)
darkubectl get namespaces                  # pick a namespace (ID column → --namespace)
darkubectl create app my-api --namespace <ns> --plan 1 --image nginx:latest
darkubectl create app -f spec.yaml         # from a YAML spec (ports, disk, env)
darkubectl create app -i                   # interactive prompts

# Or let Darkube build the image from a repository (creation_method git_repo_url).
# Needs the git provider connected to the Hamravesh account under Integration.
darkubectl create app my-api --namespace <ns> --plan 1 \
  --git-repo https://github.com/acme/my-api --git-branch main

# Logs
darkubectl logs <name>                    # last 100 lines (pod auto-detected; `logs app <name>` also works)
darkubectl logs <name> --tail 500 -f      # follow
darkubectl logs <name> --previous         # the container instance that crashed
darkubectl logs <name> --timestamps --pod <p> -c <container>
darkubectl logs <name> --tail 500 --errors  # connection/auth/error entries only; exits 1 if any (after a credential change)
darkubectl logs <name> --grep 'Timeout'     # entries matching a regexp, multi-line entries kept whole

# Terminal / exec — needs a JWT login (separate from the Api-key)
darkubectl login                          # email + password + TOTP → stores a refresh token
darkubectl get pods <name>                # an app's pods: READY, STATUS, RESTARTS, AGE
darkubectl get pods <name> -o wide        # plus the containers and why they last died
darkubectl get pods <name> -w             # a line per change, like kubectl get pods -w
darkubectl exec app <name> -- ls -la      # run a command in a pod
darkubectl cp ./site <name>:/usr/share/nginx/html   # files or directories, either way
darkubectl cp <name>:/var/lib/app/dump.sql ./   # a copy from a pod is private to your user
darkubectl terminal app <name>            # interactive shell (auto-detects the pod; alias: shell)
darkubectl terminal app <name> --pod <p> -c <container>
```

Output format is controlled by `-o/--output`: `table` (default), `wide`, `json`, `yaml`, or `name` — and, for `get apps`, `spec`, the file `create -f` and `apply -f` read. Scope any single command to a different tenant with `-n <org>`.

### The app spec file

Flags cover the flat fields. Ports, persistent storage and environment variables are nested, so they are `--file` only:

```yaml
name: masstransit-dev
namespace: "175864"        # id, or a name — ids always work, see below
plan: "1"                  # plan NAME from `get plans`, or its id
image: masstransit/rabbitmq:3.13.1
replicas: 1
svcType: ClusterIP         # or LoadBalancer; defaults to ClusterIP
ports:                     # keyed by name; "main" is the one ingress targets
  amqp: {containerPort: 5672, servicePort: 5672, protocol: TCP}
  main: {containerPort: 15672, servicePort: 15672, protocol: TCP}
disk:
  sizeInGi: 4
  setFsGroup: true
  storageClassName: rawfile-btrfs   # required — omitting it makes the API 500
  partitions:
    - {name: data, mountPath: /var/lib/rabbitmq/mnesia, subPath: data}
envs:
  - {name: RabbitMq__Host, value: masstransit-dev.talaland-dev.svc}
secretEnvs:
  - {name: RabbitMq__Password, value: hunter2}
```

**`command` is split on whitespace; `args` is not.** This is the sharpest edge in the API and it is not documented anywhere upstream:

```yaml
command: /bin/sh -c      # SPLIT   -> ["/bin/sh", "-c"]
args:    echo hi         # NOT split -> ["echo hi"], one single argument
```

The arrangement everyone writes first — `command: /bin/sh` with `args: -c echo hi` — hands the container `"-c echo hi"` as one token, and busybox reads the space as another flag: `/bin/sh: illegal option -`, crash-looping, with nothing in the API response pointing at the cause. Put the words that need splitting in `command`, and the script whole in `args`: since `args` is never split, `sh -c` receives it as the single argument it wants, spaces and all. `create app`, `set command` and `apply` warn when `args` contains whitespace and `command` is not a shell ending in `-c`, and refuse a multi-element `args` list.

Both fields accept a string or a list, so `command: ["/bin/sh", "-c"]` works too.

A spec can also carry what the create call itself ignores; `apply -f` sets these with a follow-up write once the app exists:

```yaml
autoscale: {min: 2, max: 6, cpuPercent: 70}   # replaces replicas: the autoscaler owns the count
probes:
  readiness: /healthz                         # a bare path: Darkube's fixed timing
  liveness: {path: /healthz, port: 8000, initialDelaySeconds: 60, periodSeconds: 15, timeoutSeconds: 5, failureThreshold: 4}
plan: dynamic                                 # memory and cpu apply only to a dynamic plan
memory: 1500M
cpu: 750m
```

**A bare probe path gets timing you cannot change.** Darkube renders `readiness_probe_path`/`liveness_probe_path` with a 5-second initial delay, a 1-second period, a 2-second timeout and three failures, so a liveness probe restarts any container that is not answering about eight seconds after it starts — an app that boots slower than that (Django, Celery Flower, a JVM) crash-loops forever. Any timing, `--port` or `--*-exec` flag on `set probe`, or a mapping instead of a path in a spec, writes a full Kubernetes probe into `custom_config.container` instead, where every field is yours; `exec` runs its command with `sh -c`. Each probe lives in one place: writing either form clears the other, and removing a probe (`--liveness ""`, `--clear`, or leaving the kind out of a spec's `probes`) removes both.

`replicas` left out means one at creation, and "leave it alone" on `apply`. That goes for every field: `apply` changes what the spec names and leaves the rest, so a trimmed file never resets anything by omission. `get apps -o spec` writes this format — secret values and domains are left out and named on stderr, since a spec should not carry secrets in the clear and `set domain` owns the second.

For an app Darkube builds itself, replace `image` with a `git` block:

```yaml
git:
  repoUrl: https://github.com/acme/my-api
  branch: main
  dockerfile: ./Dockerfile     # default
  provider: Github             # default: inferred from the URL
```

These can also be changed after the fact. The API has no partial update — `PATCH` is unimplemented and returns 500 — so every mutation is a read-modify-write of the whole app, which `darkubectl` does for you. Most fields have a dedicated command (`set env`, `set domain`, `set image`, `set command`, `set probe`, `set resources`, `set disk`, `autoscale`), each of which reads the app back afterwards: the API answers 202 to a write it then discards, so a change it silently dropped is reported as an error. Anything else goes through `patch app`, which merges your JSON into the current object and writes it back. The one caveat of that approach: a console edit made between the read and the write is lost.

Namespaces resolve by name when they already contain an app; a brand-new empty project has to be referenced by id, which `get namespaces` prints.

**A multi-port spec is not proven to work.** The example above is the real `masstransit-dev` spec, and the app it produced has no container ports and no Service at all — `darkube deploy` reported success and said nothing. Every single-port app created alongside it got its Service, so `main` on its own is the shape known to work. Treat the second port as unverified rather than broken: that app was later deleted and its release orphaned (see below), which is a second candidate explanation nobody has separated from the first.

### Reaching a service from outside

There are two ways, and they are not equivalent.

**`set svc-type <app> LoadBalancer`** asks the cluster for a public address. It is one command, needs nothing installed, and changes the running app in place — the type is a field on the app object like any other, so there is no delete-and-recreate and no risk of stranding the Helm release. Use it for something that is meant to be public.

Two things about it are worth knowing before you reach for it. The first is that **the port that answers is the allocated `nodePort`, not the `servicePort`.** Hamravesh fronts LoadBalancer services with a shared gateway, so an app whose `servicePort` is 5432 is reached on something like `:30410`, and the `servicePort` itself refuses connections — which reads as a broken exposure rather than a wrong port. The command prints the endpoint that actually works, and `describe app` reports it as `svc.externalAddress` alongside the per-port `nodePort`:

```sh
darkubectl set svc-type postgres-dev LoadBalancer
```

```text
app/postgres-dev service type set to LoadBalancer

reachable at:
  c41ac067-….hsvc.ir:30410   (main, container port 5432)
note: that is the nodePort, not the service port. The gateway is shared, so the
      service port itself refuses connections.
```

The second is that there is now **nothing between the internet and the app but whatever authentication the app itself asks for**. For a database reachable with a superuser account, that is usually the wrong trade, which is what the other option is for.

**`tunnel`** runs a [chisel](https://github.com/jpillora/chisel) server as an ordinary app and forwards local ports through it. Nothing is published: the tunnel rides the HTTP ingress the app already has, and only someone holding the credential minted at `tunnel up` can use it.

```sh
darkubectl tunnel up --namespace talaland-dev --subdomain tld-tunnel
darkubectl tunnel connect 1433:mssql-dev.talaland-dev.svc:1433
# -> localhost:1433 reaches the in-cluster database
```

`REMOTEHOST` is resolved inside the cluster, so it is the in-cluster address — `describe app` reports it as `svc.internalAddress`. Forwarding to `localhost` is rejected, because it would resolve to the tunnel pod's own (empty) loopback and produce a tunnel that connects and then refuses everything.

The credential is stored with your other credentials at creation, so `connect` needs no second lookup; `get env --show-secrets` on the tunnel app can recover it if it is lost. `--auth` and `$DARKUBE_TUNNEL_AUTH` override it, which is what a CI job or a second machine wants.

The point of the tunnel is that it needs no cluster credentials at all. `kubectl port-forward` is the obvious alternative and often is not available: on Hamravesh it means an OIDC exec plugin and a browser login, and the RBAC a Darkube user is given is frequently read-only or absent — so the person who can deploy the app cannot necessarily reach it. Neither side of the tunnel installs anything: the server is an app, and the chisel client is linked into this binary. `--chisel-binary` runs an external one instead, for a different version or a patched build.

**Handing a tunnel to someone else** is `--host`, and it is the flag that makes this useful beyond your own laptop:

```sh
darkubectl tunnel connect --host tld-tunnel.darkube.app --auth tunnel:… \
    27017:mongodb-stage.talaland-stage.svc:27017
```

With `--host` the command makes no API call, so whoever runs it needs no Darkube account, no tenant and no login — only this binary, the hostname and the credential. Without it the tunnel app is looked up by name, which needs all three. `tunnel up` prints the exact `--host` line to pass on, credential included.

The hostname has to be one the other side can actually resolve. A platform subdomain (`--subdomain`, `*.darkube.app`) answers with a **private** address and is reachable only from inside Hamravesh's network, so for an outside collaborator the tunnel needs either a real domain CNAMEd at the cluster (`--host` on `tunnel up`, pointed at the `ingress_cname_address` from `get domains`) or a LoadBalancer on the tunnel app — which exposes chisel rather than the database, and chisel's own SSH layer keeps the forwarded traffic encrypted even over plain `http://`. `--host` accepts `host`, `host:port` or a full URL, and keeps an explicit scheme.

### Orphaned releases

Deleting an app removes it from the API at once and tears its Helm release down separately — and the release is routinely left behind. It keeps running, keeps its `darkube.hamravesh.com/app-id` label, and keeps the name, so recreating under that name fails with `SameHelmReleaseNameExists` indefinitely. Neither side shows this on its own: `get apps` cannot list an app that no longer exists, and the cluster looks entirely normal.

`get orphans` is the reconciliation, comparing the tenant's apps against the Deployments in a cluster:

```sh
darkubectl get orphans --context <ctx> --namespace <ns>
```

```text
NAME              NAMESPACE      KIND       APP-ID
masstransit-dev   talaland-dev   orphaned   a5895ea3-ebea-4356-af55-e60835fd47f0
redis-dev         talaland-dev   orphaned   72050779-4c43-4c29-90c1-86d0ca066d5f
```

`orphaned` is a workload whose app is gone; `no-workload` is the reverse, an app with nothing in the cluster carrying its id. Only namespaces the cluster returns are compared, because a tenant's apps span several clusters while one kubeconfig context reaches one of them.

Clearing an orphan needs the console or Hamravesh support — there is no `force`/`adopt` flag on create and no release endpoint in the API. The command tells you the name is taken and why; it cannot free it.

This shells out to `kubectl` rather than linking client-go, which keeps the dependency tree small and inherits whatever kubeconfig, context and OIDC exec-plugin credentials already work for you.

### Logging in

`darkubectl login` obtains a Console JWT and stores the (long-lived) refresh token, from which access tokens are minted automatically. There are several ways to provide it — a refresh token is as powerful as a full login:

```sh
darkubectl login                              # interactive: email + password + TOTP (2FA)
darkubectl login --refresh-token <token>      # store an existing refresh token (no 2FA)
some-vault get token | darkubectl login --refresh-token-stdin
export DARKUBE_REFRESH_TOKEN=<token>          # refresh token from the environment
export DARKUBE_ACCESS_TOKEN=<jwt>             # a ready access token (used verbatim)
```

The account API key **cannot** open a pod terminal or create apps — the exec websocket (`wss://…/ws/aexec/`) and app creation require the JWT. Force the JWT even when an Api-key is configured by unsetting it: `DARKUBE_TOKEN= darkubectl …`.

## What works, and what does not

The Darkube API has no public documentation; every endpoint here was reverse-engineered against a live account and is noted as confirmed or not in [`CLAUDE.md`](CLAUDE.md). Two things to know up front:

- **There is no partial update** — `PATCH` is not implemented and returns a bodyless 500 on both API versions, so every write is a read-modify-write of the entire app via `PUT`. `darkubectl` handles that; the visible consequence is that a console edit racing your command is lost.
- **Delete is asynchronous and orphans releases** — see [Orphaned releases](#orphaned-releases). `get orphans` exists because this is the common case, not the edge case. Editing an app in place is safer than delete-and-recreate, which is what strands releases.

**Managed services are ordinary apps.** A oneclick Redis, Postgres, Grafana or Prometheus is not a separate resource with a separate endpoint — it is an app in the same list, distinguished only by its `creation_method` (`redisnew`, `postgresqlnew`, `grafana`, …). Probing for a dedicated managed-services API in 2026-08 found nothing but 404s. `get apps -o wide` shows the type, `--type` and `--managed` filter on it, and `logs`, `describe` and `get env` work on them like any other app. The caveat is access: a service provisioned under an organization your account cannot see will not appear at all, no matter what you know its URL to be.

Two things the API will not let you do, whatever the CLI offers:

- **Secret environment values live in a vault**, and the app read returns them blank. `get env --show-secrets` reads them from the vault and `set env --secret NAME=VALUE` (or `--secret --remove NAME`) changes them, both through the same routes the console uses. A secret write reads every current value and sends the whole list back, and is verified by reading the vault again. `set env` without `--secret` refuses to shadow a secret with a plain variable.
- **You cannot mount an arbitrary config file into a docker-image app.** `custom_config` is the app's Helm chart values and is silently filtered against the chart's schema — for a docker-image app only `hpa` and `container` (probes) survive. The `config.files` mechanism that would render a ConfigMap exists only on marketplace charts like redis and postgres. Use environment variables, or bake the file into the image.

Everything else — listing, describing, logs, exec, terminals, create, edit, deploy tokens, notifications, alerts — is confirmed working.

`rollout history`, `top`, `registry`, `deploy`, `get manifests`, `get ci-config`, the permission commands, the domain checks, `get disks`, `get databases`, `get services`, `get suggestions`, `get balance`, `get invoices`, `get members`, `get invitations`, the API key commands, the `storage` commands and the reads of `build` are confirmed working. `build start`, `retry` and `stop` are implemented from the console's own calls but not yet exercised. `create invitation` and `join` are implemented from the console's own calls and not yet exercised, since each one sends or accepts a real invitation.

**Managed Kubernetes (KaaS)** is its own service under `/podolica`, on the same host and credential. `get clusters`, `describe cluster`, `kaas backups`, `kaas whitelist get` and `kaas kubeconfig` are confirmed working. The API server whitelist has no add or remove route — a write replaces the whole list — so `add` and `remove` read the list, send every entry back with the change, and read it again to confirm; an `add` of an address already present sends nothing, and a change that would empty the list is refused, since what the platform does with an empty one has not been tried. The add and remove write path is covered by tests against a fake server and has been run against a live cluster only as the no-op. `kaas rotate-kubeconfig` is wired from the console's own call and has never been sent; it is refused over MCP. The downloaded kubeconfig sets `insecure-skip-tls-verify: true`, as the console's does.

## Development

The recipes are in the `justfile` ([`just`](https://github.com/casey/just)); run `just` to list them. `just check` runs what CI runs: the format check, `golangci-lint`, the build and the race tests. `just lint-md` checks Markdown when documentation changes. `just binary` builds the CLI in `bin/`, and `just install` installs it to the Go binary directory.

The same checks without `just`:

```sh
go build ./...
go test -race ./...
golangci-lint run ./...
```

The demo GIF is generated with [VHS](https://github.com/charmbracelet/vhs):

```sh
brew install vhs
vhs demo/demo.tape     # runs against your configured tenant → assets/demo.gif
```

Architecture, the reverse-engineered API/auth details, and contributor conventions live in [`CLAUDE.md`](CLAUDE.md).

## Contributing

Issues and pull requests are welcome — especially new endpoint findings, since the API surface is mapped by observation. Keep `golangci-lint` at zero issues and `go test -race ./...` green, and the CI will agree with you. [`CONTRIBUTING.md`](CONTRIBUTING.md) says where new code goes, which tests a change needs and what a pull request should contain.

If `darkubectl` saved you a trip to the console, a ⭐ helps other Darkube users find it.

## Who is behind darkubectl

`darkubectl` is built and maintained by [Raha Cloud](https://rahacloud.com/en), an infrastructure and DevOps consulting team and a Hamravesh partner. We use it every day on the Darkube tenants we operate. If you would rather have someone migrate to or run Darkube and Kubernetes for you, [get in touch](https://rahacloud.com/en#contact).

---

<div align="center">
  <img src="assets/darkubectl.jpg" alt="The Raha Cloud panda at work" width="360">
  <br>
  <sub>Built and maintained by <a href="https://github.com/rahacloud">Raha Cloud</a> · GPL-3.0</sub>
</div>
