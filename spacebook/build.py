#!/usr/bin/env python3
"""Build the SpaceBook Mattermost plugin bundle for supported platforms."""
import json
import os
import pathlib
import shutil
import subprocess
import tarfile

ROOT = pathlib.Path(__file__).resolve().parent
manifest = json.loads((ROOT / "plugin.json").read_text())
build = ROOT / "build"
bundle = build / manifest["id"]
if bundle.exists():
    shutil.rmtree(bundle)
(bundle / "server" / "dist").mkdir(parents=True)
(bundle / "webapp").mkdir()
(bundle / "fonts").mkdir()
(bundle / "assets").mkdir()
subprocess.run(["npm", "run", "build:webapp"], cwd=ROOT, check=True)
shutil.copy(ROOT / "plugin.json", bundle / "plugin.json")
shutil.copy(ROOT / "webapp" / "main.js", bundle / "webapp" / "main.js")
shutil.copy(ROOT / "webapp" / "fonts" / "OFL.txt", bundle / "fonts" / "OFL.txt")
shutil.copy(ROOT / "webapp" / "spacebook.svg", bundle / "assets" / "spacebook.svg")
for name, goos, arch in [("linux-amd64", "linux", "amd64"), ("linux-arm64", "linux", "arm64"), ("darwin-arm64", "darwin", "arm64")]:
    env = {**os.environ, "CGO_ENABLED": "0", "GOOS": goos, "GOARCH": arch}
    subprocess.run(["go", "build", "-trimpath", "-o", str(bundle / "server" / "dist" / ("plugin-" + name)), "./server"], cwd=ROOT, env=env, check=True)
archive = build / ("spacebook-" + manifest["version"] + ".tar.gz")
with tarfile.open(archive, "w:gz", format=tarfile.GNU_FORMAT) as tar:
    tar.add(bundle, arcname=manifest["id"])
print(archive)
