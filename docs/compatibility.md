# Platform compatibility and manual steps

Outfit can preview four public profiles on macOS, Debian-family Linux, Fedora-family Linux, and Windows. Use the [profile browser](https://getoutfit.dev/profiles/) to inspect the pinned release's exact package choices, provider mappings, and manual steps for a target.

This snapshot covers engine `v0.1.0-alpha.3` and public profiles `v0.1.0-alpha.2`. The automated checks below ran on engine commit [`812d7e8`](https://github.com/johnhenning/outfit/commit/812d7e885fe35aee78cfb39477f79a15b48a7844) on October 26, 2026 (UTC). The [Pages workflow](https://github.com/johnhenning/outfit/actions/runs/40254981705) generated the public browser with the released CLI and its pinned public bundle.

- **Preview** means the public defaults resolved for a simulated target. Check the resulting notes for unavailable packages.
- **Runner CI** means the automated checks passed on that runner OS. It covers Go tests and bootstrap fixtures.
- **Install evidence** records only the actions exercised on the stated machine or container.

| Target | Public preview | Runner CI | Install evidence and remaining checks |
| --- | --- | --- | --- |
| macOS | arm64 and amd64 | [macOS](https://github.com/johnhenning/outfit/actions/runs/40254979791) | Verify the full personal Mac Dev profile and standalone dotfiles on clean Apple Silicon. Intel app availability can differ. |
| Debian / Ubuntu | arm64 and amd64 | [Ubuntu](https://github.com/johnhenning/outfit/actions/runs/40254979791) | [Ubuntu 24.04 container smoke](https://github.com/johnhenning/outfit/actions/runs/40254979814) installed `jq`, detected it on rerun, and applied a synthetic dotfile. Verify the full public Dev profile on a clean Ubuntu VM. |
| Fedora | arm64 and amd64 | No Fedora runner in the engine matrix | Verify a clean DNF-based profile install. |
| Windows | arm64 and amd64 | [Windows](https://github.com/johnhenning/outfit/actions/runs/40254979791), including PowerShell bootstrap fixtures | Verify native desktop setup with WinGet on a clean machine. |
| WSL | Preview the distro's package mappings with the Debian or Fedora target | WSL detection is covered by Go tests | Enable WSL and restart if needed, choose a distro, then run Unix setup inside it. Verify this flow on a clean Windows host. |

The [alpha.3 release notes](https://github.com/johnhenning/outfit/releases/tag/v0.1.0-alpha.3) also record a real run of the published Unix CLI installer into a disposable directory. That run exercised CLI installation and PATH guidance.

## Manual steps to expect

- **Personal Mac Dev and Everyday.** Sign in to apps separately and activate paid software as needed. Everyday includes manual Setapp installs and login-item choices. Install personal shell and editor configuration through the separate dotfiles repo. See each profile's exact handoffs in [outfit-personal](https://github.com/johnhenning/outfit-personal#steps-that-still-need-interaction).
- **Public Ubuntu Dev.** Review privileged APT actions before applying. Public dotfile presets are opt-in and use the separate `outfit dotfiles` command. Record any additional handoffs during the clean VM run. [Public profile defaults](https://github.com/johnhenning/outfit-profiles#readme)
- **Windows and WSL.** Use PowerShell for the Windows profile and a shell inside the chosen WSL distro for Linux tooling. Each has its own home and package manager.
- **Compute and Media.** Configure GPU drivers, storage, and media services explicitly as applicable. [Platform boundaries](../README.md#dotfiles-and-platform-boundaries)

For each clean install, record the OS version and architecture, engine and bundle pins, profile and presets, first-run and rerun results, and any manual steps. Update the corresponding row when that evidence is available.
