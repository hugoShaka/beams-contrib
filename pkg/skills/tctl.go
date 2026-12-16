package skills

import _ "embed"

//go:embed test-tctl/scripts/other-cluster.sh
var otherClusterScript []byte

var tctl = Skill{
	Name:        "tctl",
	Description: "instructions on how to use tctl, get the right version and build",
	Body: `
## Choosing the tctl version and binary

1. If the user provided a codebase and wants to test a specific code change, go to "fresh build"
2. If the user provided a specific tctlk version to test, go to "existing artifact"
3. If the user doesn't want to test a specific tctl code change or version, go to "local tctl"

### Fresh build

You must have access to the teleport codebase, "make", and "go".

Run "make build/tctl". This creates the eponymous file.

If compilation fail:
- because of a missing dependency -> install the dependency and retry
- because of something else -> stop immediately and ask the user

### Existing artifact

#### Official build

Official builds have no pre-release part in their version. e.g. 19.0.3

You must:
- Set the env var "TELEPORT_TOOLS_VERSION='19.0.3'"
- Use the tctl from the PATH, it will download and re-execute the specified version

#### Pre-release build

Pre-release builds have a pre-release part. e.g. 19.0.3-rc.1

You must:
- Set the env var "TELEPORT_TOOLS_VERSION='19.0.3-rc.1'"
- Set the env var "TELEPORT_CDN_BASE_URL='https://cdn.cloud.gravitational.io'"
- Use the tctl from the PATH, it will download and execute the specified version

## Which cluster

You much chose which cluster to connect to.

1. If the user specified local cluster, follow "local-cluster"
2. List available remote clusters by doing "ls ~/remote"
3. If the user specifies remote cluster, follow "remote-cluster"
4. If the user wants to test a feature requiring a custom Teleport Auth or Proxy build, use a remote server
5. If unclear, ask the user to chose.

### Local cluster

You can invoke tctl directly, it will reuse the current identity.

### Remote cluster

If tctl must be run against a different cluster:
- you need to know which cluster to connect to
- the cluster identity is available in "~/remote/<cluster-name>/user/identity"
- every "tctl" invocation MUST BE wrapped by "scripts/other-cluster.sh".
  e.g. "scripts/other-cluster.sh tctl #args..."
- every tctl command must have the following 2 args:
  - -i <identity_file>
  - --auth-server=<teleport-cluster-addr:443>
`,
	Files: map[string]File{
		"scripts/other-cluster.sh": {Content: otherClusterScript, Executable: true},
	},
}
