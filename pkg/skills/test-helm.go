package skills

var testHelm = Skill{
	Name:        "test-helm",
	Description: "instructions on how to test Helm charts. This must be read before calling any `helm command`.",
	Body: `

## Finding charts

run: 

GOWORK=off CGO_ENABLED=0 go -C build.assets/tooling tool -n helm-janitor list

## Running chart

You must not use the official teleport chart repo unless specified otherwise by the user.
You must invoke charts using the directory output in the "finding charts" section.

On every helm invocation or values.yaml, you must set teleportVersionOverride: 18.11.13

Without this, the chart will deploy an image that doesn't exist.

Run all Helm commands with --wait.

All helm releases must be named 'test-<testname>', and live in a namespace with the same name to avoid conflicts.

## Differentiating clusters

Always differentiate:
- the "access" Teleport cluster used to access the Kubernetes cluster using kubectl
- the "target" Teleport cluster used to test the feature (e.g. joined by the agent chart)

## Accessing kube

Run "tsh kube ls" against the access cluster.
Wrap the kubectl and Helm commands in "tsh proxy kube <cluster-name> --exec ..."

`,
}
