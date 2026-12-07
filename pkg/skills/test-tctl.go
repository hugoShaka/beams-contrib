package skills

import _ "embed"

//go:embed test-tctl/scripts/other-cluster.sh
var otherClusterScript []byte

var testTctl = Skill{
	Name:        "test-tctl",
	Description: "instructions on how to build and run tctl for testing purposes",
	Body: `
## Building

Run "make build/tctl". This creates the eponymous file.

## Running

Never use "tctl" from PATH unless explicitly said otherwise. Always invoke "build/tctl".

### Against the current cluster

You can invoke tctl directly, it will reuse the current identity.
When creating resources, prefix them with "test-".
Do not edit existing cluster resources unless explicitly specified otherwise by the user.

### Against another cluster

If tctl must be run against a different cluster:
- the user must provide a proxy address and an identity file. If it's not the case, ask the user immediately.
- every "tctl" invocation must be wrapped by "scripts/other-cluster.sh". e.g. "scripts/other-cluster.sh tctl #args..."
- every tctl command must have the following 2 args:
  - -i <identity_file>
  - --auth-server=<teleport-cluster-addr:443>
`,
	Files: map[string]File{
		"scripts/other-cluster.sh": {Content: otherClusterScript, Executable: true},
	},
}
