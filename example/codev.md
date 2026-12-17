## I want to develop with my IDE and the LLM

This is done by starting a shared environment where you and the beam can develop.

This environment is a container on your laptop so you don't experience any latency and can work locally as usual.

The beam joins you and only has access to the project you shared.

The code you and the beam write is persisted, you won't lose work when the beam exits, and can develop a single feature over multiple beams.

### Prerequisites

Log in to your beams cluster

```bash
tsh login --proxy=wild-cake.beams.sh:443
```

### Configuration

If you never used `bc`:

- install bc with:
  ```bash
  go install github.com/hugoshaka/beams-contrib/cmd/bc@latest
  ```

- configure bc with `bc config edit` and copy your beams tenant name (with the port):

  e.g.
  ```json
  {
    "default-beam-cluster": "wild-cake.beams.sh:443"
  }
  ```

### Building

Build the docker image that will be used as the codev environment.
In this example, we use `golang:latest` to get go already installed.

```bash
bc codev build golang:latest
```

You only need to do this step once, or when you want to add more tools by default in the codev.

### Creating the codev

```bash
# go to the directory containing your project
cd ~/go/src/github.com/gravitational/teleport

# start a codev, it will take a few seconds
bc codev run teleport
```

At this point, you should be able to see the codev with tsh:

```bash
$ tsh ls
Hostname Address  Labels         
-------- -------- -------------- 
teleport ⟵ Tunnel codev=teleport

$ bc codev ls
NAME      RUNNING  RUNTIME  CREATED
teleport  true     docker   2026-12-16 21:59:48
```

### Start a beam and inject the skills in it

Start a beam:
```bash
export BEAM_ID="$(tsh beams add -f json | jq -r '.id')"
```

Inject the skills:
```bash
bc skills inject "$BEAM_ID"
```

### Work with the beam

Join the beam with
```bash
tsh beams ssh "$BEAM_ID"
```

Run your agent harness adn tell it that you want it to use the codev:

```bash
pi "We're going to develop using the codev named 'teleport'"
```

The agent should acknowledge and use the SKILL:
```
The codev server is ready. 

- Node ID: f367fbea-d7a4-4618-a904-e0d993c9534d
- Project: /workspace, which contains the Teleport repo
- How I'll run commands: tsh ssh root@f367fbea-d7a4-4618-a904-e0d993c9534d 'cd /workspace && <cmd>'

What do you want to code and test?                                             
```

You can now tell the agent to perform any task, like you would with a local agent.

- "Add test case for X in file `a/b/c`"
- "Find where Y happens in the codebase"
- "Review the function Z in file `a/b/c`"
- ...

### Persistence and cleanup

Because the beam is working in the codev environment which is on your machine, the code will outlive the beam.

You can start another beam later and point it to the same codev.

To stop sharing the codev and its content with the beams cluster:

```bash
$ bc codev stop teleport

$ bc codev ls
NAME      RUNNING  RUNTIME  CREATED
teleport  false    docker   2026-12-16 21:59:48
bc        true     docker   2026-12-14 13:49:22
```

You can completely remove the codev with:
```bash
bc codev rm teleport
```