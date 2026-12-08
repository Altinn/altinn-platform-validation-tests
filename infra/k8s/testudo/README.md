# testudo in the k6 cluster

Runs [`testudo serve`](../../../helpers/testudo/README.md#api) in the `testudo`
namespace of the k6 cluster (`k6tests-cluster` in `k6tests-rg`). The namespace
is made by Terraform in altinn-platform, in
`infrastructure/adminservices-test/altinn-monitor-test-rg/k6_tests_rg_namespaces.tf`.

| File | What it is |
| --- | --- |
| `deployment.yaml` | One pod with the testudo image, reading its configuration from the Secret `testudo-config`. |
| `service.yaml` | `http://testudo.testudo.svc.cluster.local`, inside the cluster only. |

## The Secret

The keys are not in git. Write a configuration file as in
[Configuration](../../../helpers/testudo/README.md#configuration), with a
section for each environment testudo should answer for, and make it the Secret
`testudo-config` with the key `testudo.yaml`:

```bash
kubectl create secret generic testudo-config -n testudo \
  --from-file=testudo.yaml=path/to/testudo.yaml
```

The pod reads the file only at start, so restart it after changing the Secret:

```bash
kubectl rollout restart deployment/testudo -n testudo
```

## Deploy

```bash
kubectl apply -f infra/k8s/testudo/
```

To deploy a new image, change the tag in `deployment.yaml` to the commit of the
"Build and push k6 and testudo images" run that built it, and apply again.

## Try it

```bash
kubectl port-forward -n testudo service/testudo 8080:80
curl "localhost:8080/find/persons?env=at23&count=3"
```
