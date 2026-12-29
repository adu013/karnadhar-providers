# Karnadhar Providers

Official cloud provider plugins for **[Karnadhar](https://github.com/adu013/karnadhar)**—the lightweight, open-source Infrastructure-as-Code CLI written in Go.

Each cloud provider lives in its own independent Go sub-module and compiles into a standalone plugin binary (`karnadhar-provider-<name>`) that communicates with the core CLI over standard `net/rpc`.

## Quick Start

1. **Install the core Karnadhar CLI (`v0.24.0+`):**
   ```bash
   go install https://github.com/adu013/karnadhar@latest
   ```

2. **Install a provider plugin:**
   ```bash
   karnadhar plugin install aws
   karnadhar plugin list
   ```

3. **Initialize and deploy:**
   ```bash
   mkdir my-infra && cd my-infra
   karnadhar init --region ap-south-1
   karnadhar plan
   karnadhar migrate
   ```

## Available & Planned Providers

* **`aws` (`aws/v0.1.0` — Available):** 19 resource types across networking, compute, containers, serverless, IAM, databases, storage, DNS, and hosting, plus S3 state locking.
* **`digitalocean` (Planned — `v1.1`):** Droplets, VPCs, Firewalls, Managed Databases, and Spaces.
* **`gcp` (Planned — `v1.2`):** Compute Engine, VPC Networks, Cloud SQL, Cloud Run, and Cloud Storage.

## AWS Provider (`aws/`)

The AWS plugin reconciles 19 infrastructure resource types and handles remote state storage without adding cloud SDK dependencies to the core CLI binary.

### Supported Resource Groups

* **Networking & Routing (10 types):** Virtual networks, subnets, gateways, route tables, security groups, load balancers, listeners, target groups, and DNS zones/records.
* **Compute & Serverless (4 types):** Virtual machine instances, container clusters, container services, and serverless functions.
* **Identity, Data & Storage (5 types):** Execution roles, access policies, managed relational databases, object storage buckets, and web hosting apps.

### Remote S3 Backend & Locking

* **Automatic Bucket Setup:** Creates and configures a regional state bucket with encryption, versioning, and blocked public access when `backend: s3` is active.
* **Distributed Locks:** Prevents simultaneous deployments by writing atomic lock objects before applying changes.

### Runtime Plugin Architecture

1. The core CLI locates the provider executable inside `~/.karnadhar/plugins/` (or `$PATH`).
2. It launches the plugin as a local child process and communicates over standard input/output using Go's `net/rpc`.
3. Plan, apply, destroy, adopt, and state read/write calls execute inside the plugin process while the core engine manages dependency ordering and CSV audit logs.

## Building & Testing Locally

To compile and install the AWS provider plugin directly from source into your local plugin directory:

```bash
cd aws
mkdir -p ~/.karnadhar/plugins
go build -o ~/.karnadhar/plugins/karnadhar-provider-aws .
karnadhar plugin list
```

## Creating a New Cloud Provider Plugin

Each provider in this repository is an independent Go module importing `https://github.com`:

1. Create a new directory (for example, `digitalocean/`) and initialize `go.mod`:
   ```bash
   mkdir digitalocean && cd digitalocean
   go mod init https://github.com
   go get https://github.com
   ```
2. Implement `engine.Reconciler` (and optionally `engine.Adopter`) for each cloud resource, plus a `Setup(ctx, workDir, cfg)` function returning `(migration.Store, *engine.Engine, error)`.
3. Serve the plugin over standard input/output in `main.go`:
   ```go
   package main

   import (
   	"fmt"
   	"os"

   	"https://github.com"
   )

   func main() {
   	if err := sdk.Serve(Setup); err != nil {
   		fmt.Fprintf(os.Stderr, "karnadhar-provider-digitalocean: %v\n", err)
   		os.Exit(1)
   	}
   }
   ```

## Contributing

Pull requests for new resource types, bug fixes, and new cloud providers (`digitalocean/`, `gcp/`, `azure/`) are welcome. Tag releases per sub-module using `<provider>/v<major>.<minor>.<patch>` (for example, `aws/v0.1.0`).

## License

**Apache 2.0** — Free and open-source forever, with no CLA required from contributors.
