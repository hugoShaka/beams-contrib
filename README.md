## Beams contrib

A set of primitives to implement your own workflow on Beams.
They are meant to be minimal and be composed together in your own scripts.

Install with:
```
go install github.com/hugoshaka/beams-contrib/cmd/bc
```

## Tools

| Name | Description |
|---|---|
| [`bc codev`](#bc-codev) | Local container as SSH node |
| [`bc connect`](#bc-connect) | Beam access to other clusters |
| [`bc skills`](#bc-skills) | Agent skills |
| [`bc git`](#bc-git) | Push branch to beam |

### `bc codev`

Creates a local Docker container, mount the current dir in `/workspace`, and join the Beams cluster as an SSH agent.

This is used to accommodate mixed IDE/agent development flows.

Instead of sync-ing the code with the beam and working remotely, the code lives and builds locally and the agent is the one working remotely.

Unlike a human, the LLM agent can deal with the extra latency and the added friction of working on a remote server.

Example:
```bash
# New codev
bc codev run --auth-server=wild-cake.beams.sh:443 --image=teleport.dev/beams-codev:latest primary

# New beam
BEAM_ID=$(tsh beams add -f json | jq -r '.id')

# Inject skills
bc skills inject "$BEAM_ID"

# go into the beam
tsh beams ssh "$BEAM_ID"

# In the beam, run a request.
pi "/codev primary
Read the go.mod go toolchain version"
```

Current limitations:
- requires Teleport to be in the image (might lift it later by checking if teleport is here in teh entrypoint, and installing it otherwise)
- requires being root in the image
- does not read docker context, uses DOCKER_HOST

### `bc connect`

Generates a token and runs tbot in a beam so the agent can access resources not enrolled into the beam cluster.

This is used is 2 cases:
- When you don't have full administrative privilege in the beam cluster
- When you need to test against a cluster with a specific version/featur(e.g. scopes)

Example:
```bash
# log in both clusters
tsh login --proxy=wild-cake.beams.sh:443
tsh login --proxy=hugo-scopes-1.cloud.gravitational.io:443

# start beam
BEAM_ID=$(tsh beams add -f json | jq -r '.id')

# connect the beam to the target cluster
bc connect wild-cake.beams.sh:443 hugo-scopes-1.cloud.gravitational.io:443 "$BEAM_ID"

# inject the skills in the beam
bc skills inject "$BEAM_ID"

# go into the beam
tsh beams ssh "$BEAM_ID"

# In the beam, run a request.
pi "Run 'tctl status' against hugo-scopes-1.cloud.gravitational.io using the identity in 'remote/'."
```

### `bc skills`

Renders skills for the agent to use. Skills include:
- instructions on how to join a codev
- instructions on how to test a helm chart
- instructions on how to test tctl

Example:
```bash
# start beam
BEAM_ID=$(tsh beams add -f json | jq -r '.id')

# inject skills
bc skills inject "$BEAM_ID"
```

### `bc git`

Pushes a git branch into a beam. Uses a shallow clone by default to make the process faster.

This is used in 2 cases:
- the beam doesn't have access to the git repo
- you want the beam to review a specific PR

Example:
```bash
# start beam
BEAM_ID=$(tsh beams add -f json | jq -r '.id')

# push commits to review
bc git push --proxy=wild-cake.beams.sh:443 --base=origin/master --target=HEAD "$BEAM_ID"

# SSH and ask the beam to review the last
tsh beams ssh "$BEAM_ID"
# In the beam, run a request.
pi "In 'code/' read and review the ungrafted commits."
```