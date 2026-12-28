# plugin-restart

`charly restart <deployment>` for OpenCharly (`subcommand:restart`).

The command stops a deployment and starts it again. What is on the deployment's disk stays
(D-DEP-12). It works for every kind of deployment, through core's `transition` method.

## What it provides

| Key | Word | Rows |
|---|---|---|
| `subcommand` | `restart` | `run` |

## How to use it

```bash
charly restart <deployment>
```
