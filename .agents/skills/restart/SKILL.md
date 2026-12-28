---
name: restart
description: |-
  Stop a deployment and start it again with `charly restart <deployment>`, keeping what is on its disk.
---

# Restart a deployment

`charly restart <deployment>` stops the deployment and then starts it again (D-DEP-12). The
filesystem is kept. The command holds the deployment's lock for both steps (D-DEP-4), so another
command that changes the deployment fails at once, naming the holder.

| Result | When |
|---|---|
| exit 0 | the deployment is running again |
| exit 1 | the reason is printed: the deployment could not be looked up (nothing was stopped), or the stop or the start failed |

A stop that fails starts nothing. After a failure, `restart` does not put the old state back: the
deployment is in the state the driver left it in, and the printed reason says what went wrong.
