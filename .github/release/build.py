#!/usr/bin/env python3
"""Build release ZIPs. Run with Python -I and the same Go version for repeatability."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parents[2]
TARGETS = [(system, arch) for system in ("linux", "darwin", "windows")
           for arch in ("amd64", "arm64")]
GUIDES = ("LICENSE", "NOTICE.md", "README.md", "cli/emta/LICENSE",
          "cli/emta/README.md", "cli/emta/README.et.md", "cli/lhv/LICENSE",
          "cli/lhv/README.md")
SOURCE = "https://github.com/tehtu/estonia-ai-kit"


def run(command, *, cwd, env):
    return subprocess.check_output(command, cwd=cwd, env=env, text=True)


def validate_tag(tag, version):
    if not re.fullmatch(r"v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)", tag):
        raise ValueError("tag must have the strict form vX.Y.Z")
    if tag[1:] != version:
        raise ValueError("tag must match the root package.json version")


def checked_file(root, relative):
    path = root
    for part in Path(relative).parts:
        if part in ("..", "/"):
            raise ValueError("unsafe input path")
        path = path / part
        if path.is_symlink():
            raise ValueError(f"symlink input is forbidden: {relative}")
    if not path.is_file():
        raise ValueError(f"missing regular input file: {relative}")
    return path


def git_inputs(root, git, env):
    if run([git, "status", "--porcelain", "--untracked-files=all"], cwd=root, env=env):
        raise ValueError("release requires a clean Git tree, including untracked files")
    commit = run([git, "rev-parse", "HEAD"], cwd=root, env=env).strip()
    if not re.fullmatch(r"[0-9a-f]{40,64}", commit):
        raise ValueError("invalid Git commit")
    names = run([git, "ls-files", "-z"], cwd=root, env=env).split("\0")
    for name in filter(None, names):
        checked_file(root, name)
    return commit, list(filter(None, names))


def go_environment(scratch, go, git):
    # Do not inherit credentials, GOFLAGS, user Go config, workspace or proxy settings.
    env = {
        "PATH": os.pathsep.join(dict.fromkeys((str(Path(go).parent),
                                               str(Path(git).parent), os.defpath))),
        "HOME": str(scratch / "home"), "TMPDIR": str(scratch / "tmp"),
        "GOPATH": str(scratch / "gopath"), "GOCACHE": str(scratch / "cache"),
        "GOMODCACHE": str(scratch / "modules"), "GOENV": "off", "GOWORK": "off",
        "GOTOOLCHAIN": "local", "CGO_ENABLED": "0", "GOFLAGS": "",
        "GOPROXY": "https://proxy.golang.org", "GOSUMDB": "sum.golang.org",
        "GOPRIVATE": "", "GONOSUMDB": "", "GONOPROXY": "", "GOVCS": "*:off",
        "GOAMD64": "v1", "GOARM64": "v8.0", "TZ": "UTC", "LANG": "C",
        "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.devnull,
    }
    for key in ("HOME", "TMPDIR", "GOPATH", "GOCACHE", "GOMODCACHE"):
        Path(env[key]).mkdir(parents=True, exist_ok=True)
    return env


def json_records(text):
    decoder = json.JSONDecoder()
    while text.strip():
        record, end = decoder.raw_decode(text.lstrip())
        yield record
        text = text.lstrip()[end:]


def dependency_notices(source, go, env):
    files = {}
    modules = {}
    for tool in ("emta", "lhv"):
        cwd = source / "cli" / tool
        # Enumerate production imports for every target. Never runs generators or tests.
        dependencies = []
        for system, arch in TARGETS:
            output = run([go, "list", "-deps", "-mod=readonly", "-json", "."], cwd=cwd,
                         env=dict(env, GOOS=system, GOARCH=arch))
            dependencies.extend(package["Module"] for package in json_records(output)
                                if package.get("Module") and not package["Module"].get("Main"))
        for module in dependencies:
            if module.get("Replace"):
                raise ValueError("replacement modules are not supported in release builds")
            key = module["Path"] + "@" + module["Version"]
            if key in modules:
                continue
            directory = Path(module["Dir"])
            if directory.is_symlink() or not directory.is_dir():
                raise ValueError(f"invalid dependency directory: {key}")
            licenses = []
            for path in sorted(directory.iterdir()):
                if not re.fullmatch(r"(?:LICEN[CS]E|COPYING|NOTICE|COPYRIGHT)(?:[._-].*)?",
                                    path.name, re.IGNORECASE):
                    continue
                if path.is_symlink():
                    raise ValueError(f"symlink dependency notice: {key}/{path.name}")
                if path.is_file():
                    if path.stat().st_size > 1024 * 1024:
                        raise ValueError(f"oversized dependency notice: {key}/{path.name}")
                    name = f"third-party/{key}/{path.name}"
                    files[name] = (path.read_bytes(), 0o644)
                    licenses.append(name)
            modules[key] = (module.get("Sum", ""), licenses)
    lines = ["# Go dependency notices", "",
             "Includes modules imported by production packages across all six release targets.",
             "Original notice files are included where found at the module root.",
             "Dependencies retain their own licenses. The Go standard library license is included separately.", ""]
    for key, (checksum, licenses) in sorted(modules.items()):
        lines.extend([f"## {key}", "", f"Module checksum: {checksum}"])
        lines.extend(f"- {name}" for name in licenses)
        if not licenses:
            lines.append("No root license or notice file found. Consult the module source before redistribution.")
        lines.append("")
    files["THIRD_PARTY_NOTICES.md"] = ("\n".join(lines).encode(), 0o644)
    goroot = Path(run([go, "env", "GOROOT"], cwd=source, env=env).strip())
    files["third-party/go/LICENSE"] = (checked_file(goroot, "LICENSE").read_bytes(), 0o644)
    return files


def write_zip(path, files):
    # Stored entries avoid dependence on the runner's zlib version.
    with zipfile.ZipFile(path, "w", compression=zipfile.ZIP_STORED) as archive:
        for name, (data, mode) in sorted(files.items()):
            entry = zipfile.ZipInfo(name, date_time=(1980, 1, 1, 0, 0, 0))
            entry.create_system = 3
            entry.external_attr = (stat.S_IFREG | mode) << 16
            entry.compress_type = zipfile.ZIP_STORED
            archive.writestr(entry, data)


def build(root, tag, out):
    validate_tag(tag, json.loads(checked_file(root, "package.json").read_text())["version"])
    if not out.is_absolute():
        raise ValueError("--out must be an absolute path")
    for path in (out, *out.parents):
        if path.is_symlink():
            raise ValueError("output path must not contain symlinks")
    if out.exists() and (not out.is_dir() or any(out.iterdir())):
        raise ValueError("output directory must be absent or empty")
    go = shutil.which("go")
    git = shutil.which("git")
    if not go or not git:
        raise ValueError("Go and Git must be installed")
    go, git = str(Path(go).resolve()), str(Path(git).resolve())
    git_env = {"PATH": os.defpath, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.devnull}
    commit, tracked = git_inputs(root, git, git_env)
    with tempfile.TemporaryDirectory(prefix="kit-build-", dir=out.parent) as temp:
        scratch = Path(temp)
        env = go_environment(scratch, go, git)
        source = scratch / "source"
        source.mkdir()
        for name in tracked:
            if name.startswith(("cli/emta/", "cli/lhv/")):
                destination = source / name
                destination.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(checked_file(root, name), destination)
        version = run([go, "version"], cwd=source, env=env).split()[2]
        common = {name: (checked_file(root, name).read_bytes(), 0o644) for name in GUIDES}
        common["SOURCE.txt"] = ((f"Corresponding source for this release:\n{SOURCE}/tree/{commit}\n"
                                 f"Source archive:\n{SOURCE}/archive/{commit}.tar.gz\n"
                                 f"Tag: {tag}\nGo toolchain: {version}\n").encode(), 0o644)
        manifests = {name: (source / name).read_bytes() for name in tracked
                     if name in ("cli/emta/go.mod", "cli/emta/go.sum", "cli/lhv/go.mod", "cli/lhv/go.sum")}
        common.update(dependency_notices(source, go, env))
        for name, original in manifests.items():
            if (source / name).read_bytes() != original:
                raise ValueError(f"dependency discovery modified {name}")
        results = []
        for system, arch in TARGETS:
            files = dict(common)
            target_env = dict(env, GOOS=system, GOARCH=arch)
            for tool in ("emta", "lhv"):
                name = tool + (".exe" if system == "windows" else "")
                binary = scratch / name
                run([go, "build", "-mod=readonly", "-trimpath", "-buildvcs=false",
                     "-ldflags=-s -w -buildid=", "-p=2", "-o", str(binary), "."],
                    cwd=source / "cli" / tool, env=target_env)
                files[name] = (binary.read_bytes(), 0o755)
                binary.unlink()
            filename = f"estonia-ai-kit-{tag}-{system}-{arch}.zip"
            archive = scratch / filename
            write_zip(archive, files)
            for name, original in manifests.items():
                if (source / name).read_bytes() != original:
                    raise ValueError(f"build modified {name}")
            results.append((filename, hashlib.sha256(archive.read_bytes()).hexdigest()))
            # Keep cross-compilation caches bounded to one target at a time.
            shutil.rmtree(env["GOCACHE"])
            Path(env["GOCACHE"]).mkdir()
        out.mkdir(parents=True, exist_ok=True)
        for filename, _ in results:
            shutil.move(str(scratch / filename), out / filename)
        (out / "SHA256SUMS").write_text("".join(f"{checksum}  {name}\n"
                                                for name, checksum in sorted(results)), encoding="ascii")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tag", required=True)
    parser.add_argument("--out", required=True, type=Path)
    args = parser.parse_args()
    try:
        build(ROOT, args.tag, args.out)
    except (ValueError, OSError, subprocess.CalledProcessError) as error:
        parser.exit(1, f"release build failed: {error}\n")


if __name__ == "__main__":
    main()
