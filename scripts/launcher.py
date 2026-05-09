# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
import os
import subprocess
from pathlib import Path

PROJECT_DIR = Path(__file__).resolve().parent.parent

MICROMAMBA_URL = "https://micro.mamba.pm/api/micromamba/linux-64/latest"
MAMBA_ROOT = Path("/tmp/mamba")
ENV_PREFIX = MAMBA_ROOT / "env"
MICROMAMBA_BIN = MAMBA_ROOT / "bin" / "micromamba"
ENVIRONMENT_YML = PROJECT_DIR / "environment.yml"

BUILD_DIR = Path("/tmp/app")
BIN = BUILD_DIR / "main"


def run(
    cmd: list[str],
    *,
    env: dict[str, str] | None = None,
    cwd: Path | None = None,
) -> None:
    """Run a command, streaming stdout/stderr line-by-line in real time."""
    print(f">>> {' '.join(cmd)}", flush=True)
    proc = subprocess.Popen(
        cmd,
        env=env,
        cwd=cwd,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
    )
    assert proc.stdout is not None
    for line in proc.stdout:
        print(line, end="", flush=True)
    returncode = proc.wait()
    if returncode != 0:
        raise SystemExit(
            f"\nCommand failed with exit code {returncode}: {' '.join(cmd)}"
        )


def install_micromamba() -> None:
    """Download micromamba static binary to /tmp."""
    MAMBA_ROOT.mkdir(parents=True, exist_ok=True)
    run(
        [
            "sh",
            "-c",
            f"curl -Ls {MICROMAMBA_URL} | tar -xvj -C {MAMBA_ROOT} bin/micromamba",
        ]
    )
    print(f"micromamba installed to {MICROMAMBA_BIN}", flush=True)


def install_environment() -> None:
    """Create a conda environment with the Go toolchain from environment.yml."""
    run(
        [
            str(MICROMAMBA_BIN),
            "create",
            "-y",
            "-p",
            str(ENV_PREFIX),
            "-f",
            str(ENVIRONMENT_YML),
        ]
    )
    print("Go toolchain environment created.", flush=True)


def go_env() -> dict[str, str]:
    """Build environment for running the Go toolchain from the conda prefix."""
    env = os.environ.copy()
    env["PATH"] = f"{ENV_PREFIX / 'bin'}:{env.get('PATH', '')}"
    # Databricks Apps containers don't set HOME for the launcher subprocess; Go
    # uses HOME to locate its sumdb/cache directories, so point it at /tmp.
    env.setdefault("HOME", "/tmp")
    env["GOPATH"] = "/tmp/go"
    env["GOCACHE"] = "/tmp/go-cache"
    env["GOMODCACHE"] = "/tmp/go-mod"
    env["CGO_ENABLED"] = "0"
    return env


def build_app() -> None:
    """Compile the Echo app into a static binary at /tmp/app/main."""
    BUILD_DIR.mkdir(parents=True, exist_ok=True)
    env = go_env()
    go_bin = str(ENV_PREFIX / "bin" / "go")
    # `go mod tidy` resolves transitive deps and writes go.sum (which the repo
    # ships without, since the Mac dev box has no Go toolchain).
    run([go_bin, "mod", "tidy"], env=env, cwd=PROJECT_DIR)
    run([go_bin, "build", "-o", str(BIN), "."], env=env, cwd=PROJECT_DIR)
    print(f"Echo binary built at {BIN}", flush=True)


def start_app() -> None:
    """Start the Echo app, replacing the current process."""
    os.execvpe(str(BIN), [str(BIN)], go_env())


def main() -> None:
    install_micromamba()
    install_environment()
    build_app()
    start_app()


if __name__ == "__main__":
    main()
