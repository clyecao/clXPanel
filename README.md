## Quick Start

### Install this fork on Linux with `install.sh`

Use Bash and GitHub CLI (`gh`) on the server. Sign in with an account that can read this private repository, then download the installer from the release into an empty directory.

```bash
gh auth login
gh release download v3.12.0-fork.1 --repo clyecao/clXPanel --pattern install.sh &&
  bash ./install.sh
```

Run the script as the signed-in user. It downloads the package for your CPU, verifies its SHA-256 and requests sudo to install the service. On a fresh install, read the panel URL and credentials with `sudo cat /etc/x-ui/install-result.env`. Check the service with `sudo x-ui status`.

### Install this fork with Docker Compose

On a server with Git, Docker and the Compose plugin, clone the fork and build it locally.

```bash
git clone --branch main --single-branch https://github.com/clyecao/clXPanel.git &&
  cd clXPanel &&
  docker compose up -d --build
```

After the first start with an empty database, run `docker compose logs 3xui` to read the generated username and password. The panel listens on the host at `http://127.0.0.1:2053/`. For remote access, run `ssh -N -L 2053:127.0.0.1:2053 user@server` on your computer and open that URL in your browser. You can also use an HTTPS reverse proxy.

To update, check out the reviewed revision and run `docker compose up -d --build` again in the same directory.

If you originally cloned only `my-3x-ui`, switch the existing checkout to `main` once. Run these commands from the same Compose directory to reuse the existing data and certificates.

```bash
git remote set-branches origin main &&
  git fetch origin &&
  git switch main &&
  git merge --ff-only origin/main &&
  docker compose up -d --build
```
