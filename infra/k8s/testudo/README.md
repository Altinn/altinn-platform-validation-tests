# testudo in the k6 cluster

Runs [`testudo serve`](../../../helpers/testudo/README.md#api) in the `testudo`
namespace of the k6 cluster (`k6tests-cluster` in `k6tests-rg`). The namespace,
and who may use it, are made by Terraform in altinn-platform, in
`infrastructure/adminservices-test/altinn-monitor-test-rg/`:
`k6_tests_rg_namespaces.tf` and `k6_tests_rg_testudo_rbac.tf`. Members of
`AltinnPlatform-K6-Cluster-Testudo-Users` may port-forward to testudo, and the
service principal of the deploy workflow may apply the Deployment and the
Service.

| File | What it is |
| --- | --- |
| `deployment.yaml` | One pod with the testudo image, reading its configuration from the Secret `testudo-config`. |
| `service.yaml` | `http://testudo.testudo.svc.cluster.local`, inside the cluster only. |

## The Secret

The keys are not in git. Write a configuration file as in
[Configuration](../../../helpers/testudo/README.md#configuration), with a
section for each environment testudo should answer for, and make it the Secret
`testudo-config` with the key `.testudo.yaml`, the name testudo looks for in
your home folder. The pod reads it as `/config/.testudo.yaml`:

```bash
kubectl create secret generic testudo-config -n testudo \
  --from-file=.testudo.yaml=path/to/.testudo.yaml
```

The pod reads the file only at start, so restart it after changing the Secret:

```bash
kubectl rollout restart deployment/testudo -n testudo
```

## Deploy

The [Deploy testudo](../../../.github/workflows/deploy-testudo.yml) workflow
runs when the manifests or testudo change on main, and can also be run by
hand. It builds the testudo image from that commit, pushes it as
`testudo:deploy-<commit>`, and applies the manifests with the Deployment pinned
to the digest of that image, so there is no tag to change. It then waits for
the new pod to be ready. The Secret must exist first: the workflow cannot make
it, and without it the pod never starts. The same run builds the
testudo-server image, with the server build of testudo, and deploys it to
[testudo web in Azure](../../testudo-web/README.md).

By hand, with access to the cluster, which runs the `latest` image from the
"Build and push k6 and testudo images" workflow instead:

```bash
kubectl apply -f infra/k8s/testudo/
```

## Try it

```bash
kubectl port-forward -n testudo service/testudo 8080:80
curl "localhost:8080/find/persons?env=at23&count=3"
```
