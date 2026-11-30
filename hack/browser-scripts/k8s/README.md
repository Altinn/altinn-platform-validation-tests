1- Update secret.yaml

echo "MASKINPORTEN_CLIENT_PEM: $(base64 -w 0 client.pem)"

Linux
base64 -w 0 client.pem

Macos
base64 < client.pem | tr -d '\n'

Or Generate a new one

kubectl create secret generic <secret_name> \
  --from-literal=MASKINPORTEN_KID="your-kid" \
  --from-literal=MASKINPORTEN_CLIENT_ID="your-client-id" \
  --from-file=MASKINPORTEN_CLIENT_PEM=client.pem \
  --dry-run=client -o yaml

2- Generate the SealedSecret
docker run -v .:/workdir \
                --workdir /workdir \
                -u $(id -u ${USER}):$(id -g ${USER}) \
                ghcr.io/altinn/altinn-platform/k6-action-image:v0.0.41 \
                kubeseal \
        --cert https://raw.githubusercontent.com/Altinn/altinn-platform/refs/heads/main/infrastructure/adminservices-test/altinn-monitor-test-rg/k6_tests_rg_public_cert.pem \
        --secret-file secret.yaml \
        --sealed-secret-file sealedsecret.yaml \
        --format yaml

3- Apply the manifest
kubectl --context k6tests-cluster apply -f sealedsecret.yaml





Do the same for the clients.json

kubectl create secret generic maskinporten-clients \
  --namespace=my-namespace \
  --from-file=clients.json \
  --dry-run=client -o yaml