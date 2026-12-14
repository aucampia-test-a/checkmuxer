"""Every way of using checkmuxer from a Python runner. See ../README.md."""

import subprocess
import sys

DOCS = [
    ["uv", "sync", "--group", "docs"],
    ["sphinx-build", "-W", "-b", "html", "docs", "build/html"],
    ["sphinx-build", "-b", "doctest", "docs", "build/doctest"],
]


def checked(name: str, command: list[str]) -> list[str]:
    return ["checkmuxer", "run", "--name", name, "--", *command]


def docs_check() -> int:
    name = "docs"
    subprocess.run(["checkmuxer", "begin", name], check=True)
    tee = subprocess.Popen(["checkmuxer", "tee", name], stdin=subprocess.PIPE)
    exit_code = 0
    try:
        for command in DOCS:
            exit_code = subprocess.run(command, stdout=tee.stdin, stderr=subprocess.STDOUT).returncode
            if exit_code != 0:
                break
    except KeyboardInterrupt:
        exit_code = 130
        raise
    finally:
        tee.stdin.close()
        tee.wait()
        subprocess.run(["checkmuxer", "end", name, str(exit_code)], check=True)
    return exit_code


def fifo_path(name: str, stream: str) -> str:
    return subprocess.run(["checkmuxer", "fifo", name, stream], check=True, capture_output=True, text=True).stdout.strip()


def docs_check_fifo() -> int:
    name = "docs-fifo"
    subprocess.run(["checkmuxer", "begin", "--fifo", name], check=True)
    exit_code = 0
    try:
        with open(fifo_path(name, "stdout"), "a") as stdout, open(fifo_path(name, "stderr"), "a") as stderr:
            for command in DOCS:
                exit_code = subprocess.run(command, stdout=stdout, stderr=stderr).returncode
                if exit_code != 0:
                    break
    except KeyboardInterrupt:
        exit_code = 130
        raise
    finally:
        subprocess.run(["checkmuxer", "end", name, str(exit_code)], check=True)
    return exit_code


def docs_check_eval() -> int:
    script = 'eval "$(checkmuxer begin --fifo --eval docs-eval)"\n'
    script += "".join(" ".join(command) + "\n" for command in DOCS)
    return subprocess.run(["sh", "-eu", "-c", script]).returncode


def main() -> int:
    status = 0
    for name, command in [
        ("lint", ["ruff", "check", "."]),
        ("typecheck", ["mypy", "src"]),
        ("test-unit", ["pytest", "tests/unit"]),
        ("test-integration", ["pytest", "tests/integration"]),
        ("shellcheck", ["sh", "-c", "git ls-files '*.sh' | xargs shellcheck --severity=error"]),
    ]:
        status |= subprocess.run(checked(name, command)).returncode != 0
    for check in [docs_check, docs_check_fifo, docs_check_eval]:
        status |= check() != 0
    return status


if __name__ == "__main__":
    sys.exit(main())
