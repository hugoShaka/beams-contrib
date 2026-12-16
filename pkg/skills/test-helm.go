package skills

var teleportHelm = Skill{
	Name:        "teleport-helm",
	Description: "instructions about the Teleport-related Helm charts. This must be read before calling any `helm command`.",
	Body: `

## Which chart

First, you must identify which chart to use.

1. The user wants to test a specific chart code change, you have the teleport code checked out, go to "local chart"
2. The user specifies a specific chart version, or doesn't say which cersion to use, go to "existing artifact"

### Local chart

Charts are stored in the Teleport codebase in "examples/chart".

To list avialable charts, run 

GOWORK=off CGO_ENABLED=0 go -C build.assets/tooling tool -n helm-janitor list

### Existing artifact

#### Official version

Official versions don't have a pre-release part (e.g. 19.0.3).

1. Add the Teleport helm repo: helm repo add teleport "https://charts.releases.development.teleport.dev"
2. Update the repo: helm repo update
3. Always specify the chart version, including pre-release, in Helm commands with --version "chart-version"

## Using chart

Run all Helm commands with --wait.

All helm releases must be named 'test-<testname>', and live in a namespace with the same name to avoid conflicts.

Once a test is over, you must uninstall the Helm release unless specified by the user.

### Local chart

To use a local chart, you must override the Teleport version to point to an existing image.
If the user did not specify anything:
- if this is the "teleport-cluster" chart, use the latest Teleport release available
- if this is another chart (tbot, teleport-kube-agent, operator, ...), run tctl and use the version from the cluster the chart will connect to

On every helm invocation or values.yaml, you must set teleportVersionOverride: 18.11.13

Without this, the chart will deploy an image that doesn't exist.

### Existing artifact

Do not use teleportVersionOverride unless the user explicitly asks.

## Running chart

You must not use the official teleport chart repo unless specified otherwise by the user.
You must invoke charts using the directory output in the "finding charts" section.

## Which cluster

You must differentiate between:
- the "access" Teleport cluster used to access the Kubernetes cluster using kubectl
- the "target" Teleport cluster used to test the feature (e.g. joined by the agent chart)

If the user did not specify a remote teleport cluster, both "access" and "target" are the current cluster.

You just always explcicitely mention which cluster is the "target" and which is the "access" in the output.
If it's ambiguous, do not proceed and ask the user for clarification.

If the user specified a "target" cluster, only use the "access" one to talk to the kube api, and join the resource to the "target" one.

Read the "tctl" skill to know how to interact with the "target" cluster.
`,
}
