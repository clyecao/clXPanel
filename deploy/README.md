# Cloud deployment

The [cloud-init template](cloud-init/cloud-init.yaml) targets MHSanaei/3x-ui. To install clyecao/clXPanel on a Linux server with `install.sh` or Docker Compose, follow the [Quick Start](../README.md#quick-start).

| Path | What it is | Use when |
| --- | --- | --- |
| [`cloud-init/`](cloud-init/) | Generic cloud-init user-data (unattended `install.sh`) | Any cloud, no image build |
| [`marketplace/hetzner/`](marketplace/hetzner/) | Hetzner Cloud notes | Hetzner deployments |
| [`test/`](test/) | Container smoke test | Verifying the install path |
