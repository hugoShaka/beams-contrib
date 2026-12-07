## Beams contrib

A set of primitives to implement your own workflow on Beams.
They are meant to be minimal and be composed together in your own scripts.

Install with:
```
go install github.com/hugoshaka/beams-contrib/cmd/bc
```

## Tools

### `bc codev`

Creates a local Docker container, mount the current dir in `/workspace`, and join the Beams cluster as an SSH agent.

This is used to accommodate mixed IDE/agent development flows.

Instead of sync-ing the code with the beam and working remotely, the code lives and builds locally and the agent is the one working remotely.

Unlike a human, the LLM agent can deal with the extra latency and the added friction of working on a remote server.

```bash
# New codev
bc codev run --auth-server=wild-cake.beams.sh:443 --image=teleport.dev/beams-codev:latest primary
# New beam
BEAM_ID=$(tsh beams add -f json | jq -r '.id')
# Inject skills
bc skills inject "$BEAM_ID"

```

### `bc connect`

Generates a token and runs tbot in a beam so the agent can access resources not enrolled into the beam cluster.

This is used is 2 cases:
- When you don't have full administrative privilege in the beam cluster
- When you need to test against a cluster with a specific version/featur(e.g. scopes)

### `bc skills`

Renders skills for the agent to use. Skills include:
- instructions on how to join a codev
- instructions on how to test a helm chart
- instructions on how to test tctl

### `bc git`

Pushes a git branch into a beam. Uses a shallow clone by default to make the process faster.

This is used in 2 cases:
- the beam doesn't have access to the git repo
- you want the beam to review a specific PR