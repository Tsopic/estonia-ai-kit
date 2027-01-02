"""Focused release contracts. Run: python3 -I .github/release/test_build.py"""

import hashlib
import importlib.util
import json
import os
from pathlib import Path
import stat
import sys
import tempfile
import unittest
from unittest.mock import patch
import zipfile

sys.dont_write_bytecode = True
spec = importlib.util.spec_from_file_location("kit_release", Path(__file__).with_name("build.py"))
release = importlib.util.module_from_spec(spec)
spec.loader.exec_module(release)


class ReleaseTests(unittest.TestCase):
    def test_strict_version_and_symlink_refusal(self):
        release.validate_tag("v1.2.0", "1.2.0")
        for tag in ("1.2.0", "v01.2.0", "v1.2.0-rc.1", "v1.2.0\n", "v1.2.1"):
            with self.subTest(tag=tag), self.assertRaises(ValueError):
                release.validate_tag(tag, "1.2.0")
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / "real").mkdir()
            (root / "real" / "LICENSE").write_text("license")
            (root / "alias").symlink_to(root / "real", target_is_directory=True)
            with self.assertRaisesRegex(ValueError, "symlink"):
                release.checked_file(root, "alias/LICENSE")
            with patch.object(release, "run", return_value=" M cli/emta/main.go\n"):
                with self.assertRaisesRegex(ValueError, "clean Git tree"):
                    release.git_inputs(root, "/usr/bin/git", {})

    def test_six_reproducible_archives_and_isolated_builds(self):
        # The subprocess boundary pins release policy: no inherited build flags,
        # no tests or generated code execution, and explicit cross-build targets.
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp) / "repo"
            root.mkdir()
            (root / "package.json").write_text('{"version":"1.2.0"}')
            for name in release.GUIDES:
                path = root / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(f"public {name}\n")
            for tool in ("emta", "lhv"):
                (root / "cli" / tool / "main.go").write_text("package main\n")
                (root / "cli" / tool / "go.mod").write_text("module example.org/cli\n")
                (root / "cli" / tool / "go.sum").write_text("module sums\n")
                (root / "cli" / tool / ".env").write_text("SECRET=never-package")
            dependency = Path(temp) / "dependency"
            dependency.mkdir()
            (dependency / "LICENSE").write_text("dependency license")
            goroot = Path(temp) / "goroot"
            goroot.mkdir()
            (goroot / "LICENSE").write_text("Go license")
            tracked = [str(path.relative_to(root)) for path in root.rglob("*") if path.is_file()]
            calls = []
            commit = "a" * 40
            tamper_manifest = False

            def fake_run(command, *, cwd, env):
                calls.append(command)
                if command[1:2] == ["status"]:
                    return ""
                if command[1:2] == ["rev-parse"]:
                    return commit + "\n"
                if command[1:2] == ["ls-files"]:
                    return "\0".join(tracked) + "\0"
                self.assertEqual(env["CGO_ENABLED"], "0")
                self.assertEqual(env["GOENV"], "off")
                self.assertEqual(env["GOWORK"], "off")
                self.assertEqual(env["GOTOOLCHAIN"], "local")
                self.assertNotIn("SECRET", env)
                self.assertNotIn("GITHUB_TOKEN", env)
                self.assertEqual(env["GOFLAGS"], "")
                if command[1:] == ["version"]:
                    return "go version go1.27.5 linux/amd64\n"
                if command[1:] == ["env", "GOROOT"]:
                    return str(goroot) + "\n"
                if command[1:] == ["list", "-deps", "-mod=readonly", "-json", "."]:
                    if tamper_manifest and cwd.name == "emta":
                        (cwd / "go.sum").write_text("unexpected new sums\n")
                    return json.dumps({"Module": {"Path": "example.org/lib", "Version": "v1.0.0",
                                                  "Dir": str(dependency), "Sum": "h1:verified"}})
                self.assertEqual(command[1:6], ["build", "-mod=readonly", "-trimpath",
                                               "-buildvcs=false", "-ldflags=-s -w -buildid="])
                self.assertEqual(command[-1], ".")
                output = Path(command[command.index("-o") + 1])
                output.write_bytes(f"{cwd.name}:{env['GOOS']}:{env['GOARCH']}".encode())
                return ""

            outputs = []
            with patch.object(release, "run", side_effect=fake_run), \
                    patch.object(release.shutil, "which", side_effect=lambda name: "/usr/bin/" + name), \
                    patch.dict(os.environ, {"GOFLAGS": "-toolexec=malicious", "SECRET": "private",
                                            "GITHUB_TOKEN": "private"}):
                for index in range(2):
                    out = Path(temp) / f"output-{index}"
                    release.build(root, "v1.2.0", out)
                    outputs.append({p.name: p.read_bytes() for p in out.iterdir()})
                tamper_manifest = True
                failed_out = Path(temp) / "failed-output"
                with self.assertRaisesRegex(ValueError, "dependency discovery modified cli/emta/go.sum"):
                    release.build(root, "v1.2.0", failed_out)
                self.assertFalse(failed_out.exists())
            self.assertEqual(outputs[0], outputs[1])
            expected = {f"estonia-ai-kit-v1.2.0-{system}-{arch}.zip"
                        for system in ("linux", "darwin", "windows") for arch in ("amd64", "arm64")}
            self.assertEqual(set(outputs[0]), expected | {"SHA256SUMS"})
            expected_sums = "".join(f"{hashlib.sha256(outputs[0][name]).hexdigest()}  {name}\n"
                                    for name in sorted(expected))
            self.assertEqual(outputs[0]["SHA256SUMS"].decode(), expected_sums)
            for name in sorted(expected):
                with zipfile.ZipFile(Path(temp) / "output-0" / name) as archive:
                    suffix = ".exe" if "windows" in name else ""
                    self.assertEqual(set(archive.namelist()), set(release.GUIDES) | {
                        "emta" + suffix, "lhv" + suffix, "SOURCE.txt", "THIRD_PARTY_NOTICES.md",
                        "third-party/example.org/lib@v1.0.0/LICENSE", "third-party/go/LICENSE"})
                    self.assertIn(f"{release.SOURCE}/tree/{commit}", archive.read("SOURCE.txt").decode())
                    self.assertIn("h1:verified", archive.read("THIRD_PARTY_NOTICES.md").decode())
                    for entry in archive.infolist():
                        expected_mode = 0o755 if entry.filename in {"emta" + suffix, "lhv" + suffix} else 0o644
                        self.assertEqual(stat.S_IMODE(entry.external_attr >> 16), expected_mode)
                        self.assertEqual(entry.date_time, (1980, 1, 1, 0, 0, 0))
                        self.assertEqual(entry.compress_type, zipfile.ZIP_STORED)
            self.assertEqual(sum(call[1:2] == ["build"] for call in calls), 24)


if __name__ == "__main__":
    unittest.main()
