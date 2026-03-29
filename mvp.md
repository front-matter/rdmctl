# rdmx MVP — Five Steps

## 1. Project scaffold + config loading

Create the Go module, Cobra root command, and the config package. `~/.rdmx/config.yaml` must load, resolve a named instance to `(docker_context, compose_file)`, and fail clearly if the instance is unknown. This is the foundation every other step depends on — nothing works without it.

## 2. `instance` subcommands

Implement `instance list`, `instance add`, and `instance remove`. These are pure config file read/write operations, no Docker involved. Done when `rdmx instance add rogue-scholar --context hetzner-rs --compose /opt/instances/rogue-scholar/compose.yaml` round-trips correctly and `instance list` prints it.

## 3. `exec` and `shell`

The core primitive. `exec` constructs `docker --context <ctx> compose --file <file> exec <service> <cmd...>` and passes through stdin/stdout/stderr. `shell` is `exec web /bin/bash`. Once this works every named subcommand is trivial, and the tool is already useful as a raw escape hatch.

## 4. `logs`, `ps`, `restart`

Operational day-to-day commands. All three are direct `docker compose` delegations with the instance context injected. Implement `--follow` and `--tail` on `logs`. Done when you can tail a worker and restart a service without typing the context name.

## 5. `db` and `index` subcommands

The InvenioRDM-specific layer that justifies the tool's existence. `db create`, `db migrate`, `db check`, `index init`, `index rebuild` — each a one-liner calling `ComposeExec` with the hardcoded `invenio` command. Done when `rdmx db migrate rogue-scholar` runs `invenio alembic upgrade` in the right container on the right host.

---

After these five steps you have a tool that covers 90% of actual production ops tasks. `rdmx rebuild`, `rdmx stats aggregate`, `rdmx users create` are additive — same pattern, lower urgency.
