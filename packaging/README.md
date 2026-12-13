# Package Distribution (`lugotui` CLI)

LugoTUI ships prebuilt `CGO_ENABLED=0` CLI binaries for six platforms on every GitHub Release (`linux/amd64`, `linux/arm64`, `macos/amd64`, `macos/arm64`, `windows/amd64`, `windows/arm64`) along with `SHA256SUMS.txt`.

Manifests in this directory are generated deterministically from `SHA256SUMS.txt` by `.github/scripts/update_packages.py`:

- `homebrew/Formula/lugotui.rb` — Homebrew formula for macOS and Linux (`amd64` and `arm64`)
- `aur/lugotui-bin/PKGBUILD` and `.SRCINFO` — Arch Linux User Repository binary package (`x86_64` and `aarch64`)
- `scoop/lugotui.json` — Windows Scoop bucket manifest (`64bit` and `arm64`)

## Manual local generation / verification

```sh
gh release download v0.5.0 -p SHA256SUMS.txt -O /tmp/SHA256SUMS.txt
python3 .github/scripts/update_packages.py --version v0.5.0 --checksums /tmp/SHA256SUMS.txt --verify
```

## Automated publishing setup

The release workflow (`.github/workflows/release.yml`) runs `update-packages` after publishing a stable release. Each destination needs its own variables and credentials. Manifests in this repository do not indicate publication. For an existing release, verify the checksums above, then commit the formula or manifest to its destination and test the install there before advertising it.

### 1. Homebrew Tap (`VintlGvard/homebrew-tap`)

1. Create a public repository `VintlGvard/homebrew-tap` with a `Formula/` directory.
2. Add repository variable `HOMEBREW_TAP_REPO=VintlGvard/homebrew-tap`.
3. Add repository secret `HOMEBREW_TAP_TOKEN` (fine-grained PAT with `Contents: Read and write` on `VintlGvard/homebrew-tap`).
4. Users install with:

```sh
brew install VintlGvard/tap/lugotui
```

### 2. Scoop Bucket (`VintlGvard/scoop-bucket`)

1. Create a public repository `VintlGvard/scoop-bucket` with a `bucket/` directory.
2. Add repository variable `SCOOP_BUCKET_REPO=VintlGvard/scoop-bucket`.
3. Add repository secret `SCOOP_BUCKET_TOKEN` (fine-grained PAT with `Contents: Read and write` on `VintlGvard/scoop-bucket`).
4. Users install with:

```powershell
scoop bucket add lugotui https://github.com/VintlGvard/scoop-bucket
scoop install lugotui
```

### 3. Arch User Repository (`lugotui-bin`)

1. Create an AUR account at `https://aur.archlinux.org` and register an SSH public key.
2. Initialize the empty AUR repository once:
   ```sh
   git clone ssh://aur@aur.archlinux.org/lugotui-bin.git
   cp packaging/aur/lugotui-bin/PKGBUILD packaging/aur/lugotui-bin/.SRCINFO lugotui-bin/
   cd lugotui-bin && git add PKGBUILD .SRCINFO && git commit -m "feat: initial lugotui-bin v0.5.0" && git push
   ```
3. Add repository variable `AUR_PACKAGE_NAME=lugotui-bin` and secret `AUR_SSH_PRIVATE_KEY` (the corresponding SSH private key).
4. Set `AUR_KNOWN_HOSTS` to the complete `aur.archlinux.org` known_hosts entry after comparing its fingerprint with the one published on [AUR](https://aur.archlinux.org/). Publishing skips missing credentials or host pins and rejects a changed key.
5. Users install with:

```sh
yay -S lugotui-bin
```
