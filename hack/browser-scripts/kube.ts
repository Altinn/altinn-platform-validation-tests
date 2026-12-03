import { spawnSync, SpawnSyncReturns } from "node:child_process";

const CONTEXT = "k6tests-cluster";
const SEALING_CERT =
    "https://raw.githubusercontent.com/Altinn/altinn-platform/refs/heads/main/infrastructure/adminservices-test/altinn-monitor-test-rg/k6_tests_rg_public_cert.pem";

/**
 * Seals the secret with kubeseal and applies it to k6tests-cluster. The unsealed
 * secret goes over stdin, so it never touches the disk.
 */
export function sealAndApply(secret: { name: string; namespace: string }, data: Record<string, Buffer>) {
    const unsealed = JSON.stringify({
        apiVersion: "v1",
        kind: "Secret",
        metadata: secret,
        data: Object.fromEntries(Object.entries(data).map(([k, v]) => [k, v.toString("base64")])),
    });
    const sealed = pipe("kubeseal", ["--cert", SEALING_CERT, "--format", "yaml"], unsealed);
    process.stdout.write(pipe("kubectl", ["--context", CONTEXT, "apply", "-f", "-"], sealed));
}

/** Runs without a shell, so it works the same on Windows, macOS and Linux. */
export function run(command: string, args: string[]) {
    check(command, spawnSync(command, args, { stdio: "inherit" }));
}

/** Like run, but writes input to stdin and returns stdout instead of printing it. */
function pipe(command: string, args: string[], input: string): string {
    const result = spawnSync(command, args, { input, encoding: "utf8", stdio: ["pipe", "pipe", "inherit"] });
    check(command, result);
    return result.stdout;
}

function check(command: string, result: SpawnSyncReturns<unknown>) {
    if (result.error) {
        throw new Error(`Could not run ${command}: ${result.error.message}`);
    }
    if (result.status !== 0) {
        throw new Error(`${command} exited with ${result.status}`);
    }
}
