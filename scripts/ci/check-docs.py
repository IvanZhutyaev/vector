"""Check Markdown links, component versions and Go routes against OpenAPI.

Install the documentation-only dependencies listed in CONTRIBUTING.md.
"""
import json
from pathlib import Path
import re
import runpy
import subprocess
from urllib.parse import unquote, urlsplit

from markdown_it import MarkdownIt
from openapi_spec_validator import validate
import yaml


ROOT = Path(__file__).resolve().parents[2]
MD = MarkdownIt("commonmark").enable("table")


def check_docs():
    tracked = subprocess.check_output(["git", "ls-files", "-z"], cwd=ROOT).decode().split("\0")
    files = {ROOT / name for name in tracked if name}
    directories = {parent for file in files for parent in file.parents if parent.is_relative_to(ROOT)}
    targets = files | directories
    links = []
    anchors = {}
    for file in sorted(files):
        if file.suffix != ".md":
            continue
        anchors[file] = set()
        tokens = MD.parse(file.read_text(encoding="utf-8"))
        for index, token in enumerate(tokens):
            if token.type == "heading_open":
                title = tokens[index + 1].content.lower()
                anchors[file].add(re.sub(r"[^\w -]", "", title).replace(" ", "-"))
            for child in token.children or []:
                url = child.attrGet("href") or child.attrGet("src")
                if url and not urlsplit(url).scheme:
                    links.append((file, url))

    broken = []
    for file, url in links:
        parsed = urlsplit(url)
        path = (file.parent / unquote(parsed.path)).resolve() if parsed.path else file
        if path not in targets or not path.exists():
            broken.append(f"{file.relative_to(ROOT)} -> {url}")
        elif parsed.fragment and path in anchors and unquote(parsed.fragment) not in anchors[path]:
            broken.append(f"{file.relative_to(ROOT)} -> {url}")
    if broken:
        raise SystemExit("Broken local links\n" + "\n".join(broken))
    print(f"{len(links)} local references in {len(anchors)} Markdown files OK")


def check_versions(version):
    if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", version):
        raise SystemExit(f"Expected a release version X.Y.Z in OpenAPI, got {version!r}")
    package = json.loads((ROOT / "frontend/package.json").read_text(encoding="utf-8"))
    lock = json.loads((ROOT / "frontend/package-lock.json").read_text(encoding="utf-8"))
    for source, metadata in (("package.json", package), ("package-lock.json", lock),
                             ("package-lock.json packages root", lock["packages"][""])):
        if metadata["name"] != package["name"] or metadata["version"] != version:
            raise SystemExit(f"{source}: expected {package['name']}@{version}")
    ai_version = runpy.run_path(str(ROOT / "ai/app/__init__.py"))["__version__"]
    if ai_version != version:
        raise SystemExit(f"AI Core: expected {version}, got {ai_version}")
    print(f"OpenAPI, frontend and AI Core agree on {version}")


def check_api():
    contract = yaml.safe_load((ROOT / "contracts/openapi.yaml").read_text(encoding="utf-8"))
    validate(contract)
    check_versions(contract["info"]["version"])
    declared = {(method.upper(), path) for path, item in contract["paths"].items()
                for method in item if method in {"get", "post", "put", "patch", "delete", "head", "options", "trace"}}
    # The router currently registers string literals and three loops over method lists.
    # Fail explicitly when another registration style needs to be handled.
    go = (ROOT / "backend/cmd/api/main.go").read_text(encoding="utf-8")
    direct = re.findall(r'^\s*mux\.Handle(?:Func)?\("([A-Z]+) ([^"]+)"', go, re.M)
    loops = re.findall(r'for _, method := range \[\]string\{([^}]+)\} \{\s*mux\.Handle\(method\+" ([^"]+)"', go)
    if len(direct) + len(loops) != len(re.findall(r"^\s*mux\.Handle(?:Func)?\(", go, re.M)):
        raise SystemExit("Unrecognized ServeMux registration. Update the route check.")
    registered = set(direct)
    for methods, path in loops:
        registered.update((method, path) for method in re.findall(r'"([A-Z]+)"', methods))
    if registered != declared:
        raise SystemExit(f"Go only {sorted(registered - declared)}\nOpenAPI only {sorted(declared - registered)}")
    print(f"OpenAPI valid. All {len(declared)} method/path pairs match Go")


if __name__ == "__main__":
    check_docs()
    check_api()
