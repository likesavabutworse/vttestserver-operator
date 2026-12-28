# vttestserver-operator

![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)
[![Tests](https://github.com/likesavabutworse/vttestserver-operator/actions/workflows/test.yml/badge.svg)](https://github.com/likesavabutworse/vttestserver-operator/actions/workflows/test.yml)
[![Lint](https://github.com/likesavabutworse/vttestserver-operator/actions/workflows/lint.yml/badge.svg)](https://github.com/likesavabutworse/vttestserver-operator/actions/workflows/lint.yml)

`vttestserver-operator` manages ephemeral Vitess [`vttestserver`](https://vitess.io/docs/) instances on
Kubernetes. It is meant for CI pipelines and PR/preview environments, where tests need a real Vitess
instance with a predictable schema and dataset.

A `VTTestServer` resource describes an instance: its image, keyspaces, VSchema and initialization SQL. Once
an instance holds the data you want, a `VTTestServerSnapshot` captures it to S3, and any later `VTTestServer`
can restore from that snapshot, so every PR environment or CI run starts from the same known dataset.

## Features

- Describe a Vitess instance as a Kubernetes object: image, keyspaces, VSchema, init SQL.
- Snapshot an instance's data to S3 and restore it into new instances by tag.
- No controller-side state: everything is in the `status` of the objects, so the operator can run with two
  replicas and restart without affecting instances that are already running.
- Prometheus metrics for instance and snapshot counts, phases and snapshot duration 
- Published images are signed and carry an SBOM and build provenance attestation. See
  [AGENTS.md#releasing](AGENTS.md#releasing) to verify one.

## Getting started

### Prerequisites

- A Kubernetes cluster and Helm 3.
- An S3 bucket (or S3-compatible store) if you plan to use snapshots.

### Install the chart

```sh
helm install vttestserver-operator \
  oci://ghcr.io/likesavabutworse/charts/vttestserver-operator \
  --namespace vttestserver-operator-system --create-namespace \
  --version 0.2.0 # x-release-please-version
```

This installs the CRDs and the operator, watching every namespace with a ClusterRole. See
[Configuration](#configuration) to scope it to specific namespaces, or [Develop](#develop) to build your own
images instead of the published ones.

### Create your first instance

```sh
kubectl create namespace my-namespace
kubectl apply -n my-namespace -f examples/server-basic.yaml
kubectl get vttestserver -n my-namespace -w
```

`Ready` means vtgate accepts connections and any VSchema or init SQL has been applied. Find the MySQL
endpoint and connect. Any user name and password are accepted:

```sh
kubectl get vttestserver basic -n my-namespace -o jsonpath='{.status.mysql}{"\n"}'
mysql -h basic.my-namespace.svc -P 15003 -u test
```

The MySQL and vtctld Services are `ClusterIP`: reachable from inside the cluster (that hostname), not from
outside it. Connect from another pod, or `kubectl port-forward` the Service for a local client.

## Custom resources

### `VTTestServer`

A `VTTestServer` is one Vitess instance. Key fields:

- `image` -- the `vttestserver` image to run. See https://vitess.io/docs/23.0/get-started/vttestserver-docker-image/
- `keyspaces` -- name and shard count for each keyspace.
- `vschema` / `initSQL` -- a ConfigMap reference for the VSchema, and one or more ConfigMap keys of SQL that
  run once the instance is up. A keyspace with more than one shard needs a VSchema with `"sharded": true`.
- `storage` -- `ephemeral` (default; data is lost on pod restart) or `persistent` with a size. A persistent
  volume is deleted along with the instance; snapshot first if you want to keep the data.
- `restoreFrom` -- restore from a `VTTestServerSnapshot`, by `tag` (the newest snapshot under that tag) or by
  `name` (one specific snapshot). The restored keyspaces must match the snapshot's.

The instance moves through `Pending`, `Restoring` (if `restoreFrom` is set), `Starting`, `Configuring` and
`Ready`. See [examples/server-sharded.yaml](examples/server-sharded.yaml) for a full example with VSchema and
init SQL.

### `VTTestServerSnapshot`

A `VTTestServerSnapshot` captures the data of one `VTTestServer` and stores it in S3, so other instances can
restore from it later. Taking a snapshot briefly stops the source instance, archives its data directory, and
starts it again -- plan for that interruption if the source instance is in active use. `tags` let a
restoring `VTTestServer` ask for "the latest snapshot named X" instead of a specific snapshot name.
`deletionPolicy` and `ttl` control whether and when the S3 objects are cleaned up. When a whole namespace is
deleted, no Job can start in it, so the S3 objects of its `Delete` snapshots stay: an event names where they are.
See [examples/snapshot.yaml](examples/snapshot.yaml).

## Typical workflow

To reuse a dataset across CI runs or preview environments:

1. **Create a source instance.** Apply [server-basic.yaml](examples/server-basic.yaml) or
   [server-sharded.yaml](examples/server-sharded.yaml) and wait for `Ready`.
2. **Load your data.** Connect with any MySQL client and insert what your tests need.
3. **Snapshot it.** Apply [snapshot.yaml](examples/snapshot.yaml) to persist the dataset to S3.
4. **Restore it into a new instance.** Apply [restore.yaml](examples/restore.yaml), which creates a
   `VTTestServer` with `restoreFrom` pointing at the snapshot's tag.
5. **Run your tests** against the restored instance, then delete it. The snapshot in S3 is untouched.

## Architecture

| Custom resource | Kubernetes resources it manages |
|---|---|
| `VTTestServer` | A StatefulSet (one pod), a Service for MySQL (15003), a Service for vtctld gRPC (15001), and ConfigMaps. |
| `VTTestServerSnapshot` | A Job that stops the instance, uploads its data directory, and starts it again. |

For reconciliation internals, `datactl`, and leader election, see [AGENTS.md](AGENTS.md).

### Install `datactl`

The operator runs `datactl` itself, in init containers and Jobs. You only need your own copy to snapshot or
restore a local `vttestserver` data directory (e.g. a Docker volume) without a cluster:

```sh
# linux on amd64; use datactl_linux_arm64, datactl_darwin_arm64 or datactl_darwin_amd64 elsewhere
curl -fsSL -o /usr/local/bin/datactl \
  https://github.com/likesavabutworse/vttestserver-operator/releases/latest/download/datactl_linux_amd64
chmod +x /usr/local/bin/datactl
datactl --help
```

Each release also publishes a `checksums.txt` to verify the download against.

## Configuration

| Value | Description | Default |
|---|---|---|
| `manager.watchNamespaces` | Namespaces the operator watches. Empty means all namespaces. | `[]` |
| `rbac.namespaced` | Use a Role/RoleBinding per watched namespace instead of a ClusterRole. | `false` |
| `manager.replicas` | Operator replicas (leader election is always on). | `2` |
| `manager.image.repository` / `datactl.image.repository` | Operator and `datactl` image repositories. | published `ghcr.io` images |
| `crd.keep` | Keep the CRDs (and your `VTTestServer` data) when the chart is uninstalled. | `true` |
| `metrics.enabled` | Serve Prometheus metrics. | `true` |
| `prometheus.enabled` | Create a `ServiceMonitor` (requires prometheus-operator). | `false` |
| `networkPolicy.enabled` | Restrict ingress to the controller manager. | `false` |

See [dist/chart/values.yaml](dist/chart/values.yaml) for the full set.

## Scope and limitations

Instances are for testing and development, not production workloads. `vttestserver` has no authentication:
any user name and password are accepted on the MySQL port, and the vtctld gRPC port accepts unauthenticated
write calls. The operator does not create NetworkPolicies, does not seed application data beyond what you
give it in `initSQL`, and does not build or publish the `vttestserver` image. See
[docs/security.md](docs/security.md) for the full security model and a NetworkPolicy example.

## Develop

You need Go, Docker, Helm, [Tilt](https://tilt.dev) and a local Kubernetes cluster. 

```sh
make test      # unit tests and envtest (downloads the test binaries into ./bin)
make lint
make helm-check
tilt up         # builds the images, installs the chart, and starts a small S3 store (Silo)
```

In the Tilt UI, trigger the manual resources in this order: `golden-source`, `golden-seed`, `golden-snapshot`,
`pr-env`, `pr-env-verify` to run the workflow above against a real cluster. `tilt ci` runs the same
workflow non-interactively.


## Releases

Commit subjects follow [Conventional Commits](https://www.conventionalcommits.org) (`feat:`, `fix:`, ...; `!` marks
a breaking change). CI checks them, and `make hooks` checks them locally. On every push to `main`,
[release-please](https://github.com/googleapis/release-please) updates an open release PR with the next version and
its [CHANGELOG.md](CHANGELOG.md) entry. Merging that PR tags the release. The release workflow then pushes the images
and the chart to `ghcr.io` and attaches the `datactl` binaries. Before 1.0, a breaking change bumps the minor version.

## Guides

| Guide | Description |
|---|---|
| [docs/security.md](docs/security.md) | The security model and a NetworkPolicy example. |
| [AGENTS.md](AGENTS.md) | Repository layout, internals, and conventions for contributors and AI agents. |

## License

Apache License 2.0 — see [LICENSE](LICENSE).
