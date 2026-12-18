# cleaner

Deletes what the K6 tests leave behind in the k6 cluster: objects labelled
`app=k6` (the k6 operator) or `generated-by=testudo` / `generated-by=k6-action-image`
(testudo and the old generator), in the namespaces listed in `cmd/main.go`.

| Kind | Deleted when |
| --- | --- |
| TestRun | Older than 15 minutes and in stage `finished` or `error`. Also one that has not started after an hour (no stage, or `initialization`, `initialized` or `created`), for example because its initializer Pod could not start; its Jobs and Pods go with it. One that has started is never deleted before it ends. |
| Job | Older than 15 minutes and Complete or Failed. `-initializer` and `-starter` Jobs 5 minutes after they completed. |
| Pod | Older than 15 minutes and Succeeded or Failed. |
| Service | Older than 15 minutes, and its TestRun (label `k6_cr`, or `uniq_name`) has finished or is gone. The k6 operator makes one for each runner and does not delete it with the TestRun. Each Service in a namespace adds environment variables to every new Pod there, so thousands of them made Pods fail with `exec /bin/sh: argument list too long`. |
| ConfigMap | With a `uniq_name` label: older than 15 minutes, and its TestRun has finished or is gone. Without one: a month after its `generation_timestamp`. |

Objects that are still running are looked at again every 5 minutes, and never
deleted. When the cleaner starts, it goes through every object it watches, so
what piled up before is deleted then too.

### Metrics

| Metric | |
| --- | --- |
| `cleaneroperator_failed_resources{k8s_namespace, kind}` | Gauge: TestRuns in stage `error`, Jobs with the Failed condition and Pods in phase Failed, now. `kind` is `testrun`, `job` or `pod`. Failed objects are deleted after 15 minutes, so this shows the failures of about the last 15 minutes. |
| `cleaneroperator_testrun_deletions_total{k8s_namespace}` | Counter: TestRuns deleted. |
| `cleaneroperator_orphan_deletions_total{k8s_namespace, kind}` | Counter: Services and ConfigMaps of finished or deleted TestRuns deleted. `kind` is `service` or `configmap`. |

## Description

See above.

## Getting Started

### Prerequisites
- go version v1.24.6+
- docker version 17.03+.
- kubectl version v1.11.3+.
- Access to a Kubernetes v1.11.3+ cluster.

### To Deploy on the cluster
**Build and push your image to the location specified by `IMG`:**

```sh
make docker-build docker-push IMG=<some-registry>/cleaner:tag
```

**NOTE:** This image ought to be published in the personal registry you specified.
And it is required to have access to pull the image from the working environment.
Make sure you have the proper permission to the registry if the above commands don’t work.

**Install the CRDs into the cluster:**

```sh
make install
```

**Deploy the Manager to the cluster with the image specified by `IMG`:**

```sh
make deploy IMG=<some-registry>/cleaner:tag
```

> **NOTE**: If you encounter RBAC errors, you may need to grant yourself cluster-admin
privileges or be logged in as admin.

**Create instances of your solution**
You can apply the samples (examples) from the config/sample:

```sh
kubectl apply -k config/samples/
```

>**NOTE**: Ensure that the samples has default values to test it out.

### To Uninstall
**Delete the instances (CRs) from the cluster:**

```sh
kubectl delete -k config/samples/
```

**Delete the APIs(CRDs) from the cluster:**

```sh
make uninstall
```

**UnDeploy the controller from the cluster:**

```sh
make undeploy
```

## Project Distribution

Following the options to release and provide this solution to the users.

### By providing a bundle with all YAML files

1. Build the installer for the image built and published in the registry:

```sh
make build-installer IMG=<some-registry>/cleaner:tag
```

**NOTE:** The makefile target mentioned above generates an 'install.yaml'
file in the dist directory. This file contains all the resources built
with Kustomize, which are necessary to install this project without its
dependencies.

2. Using the installer

Users can just run 'kubectl apply -f <URL for YAML BUNDLE>' to install
the project, i.e.:

```sh
kubectl apply -f https://raw.githubusercontent.com/<org>/cleaner/<tag or branch>/dist/install.yaml
```

### By providing a Helm Chart

1. Build the chart using the optional helm plugin

```sh
kubebuilder edit --plugins=helm/v2-alpha
```

2. See that a chart was generated under 'dist/chart', and users
can obtain this solution from there.

**NOTE:** If you change the project, you need to update the Helm Chart
using the same command above to sync the latest changes. Furthermore,
if you create webhooks, you need to use the above command with
the '--force' flag and manually ensure that any custom configuration
previously added to 'dist/chart/values.yaml' or 'dist/chart/manager/manager.yaml'
is manually re-applied afterwards.

## Contributing
// TODO(user): Add detailed information on how you would like others to contribute to this project

**NOTE:** Run `make help` for more information on all potential `make` targets

More information can be found via the [Kubebuilder Documentation](https://book.kubebuilder.io/introduction.html)

## License

Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

