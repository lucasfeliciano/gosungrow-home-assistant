"""Fail-closed production release gate; never writes registry state."""
import base64
import json
import os
import re
import subprocess
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path


def eligible(event, ref_type, ref_name, protected, version, reachable, validated):
    return (event == "push" and ref_type == "tag" and protected == "true"
            and ref_name == "v" + version and reachable and validated
            and re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+(?:[.-][A-Za-z0-9.-]+)?", version) is not None)


def require_absent(status):
    if status != 404:
        raise RuntimeError("version image already exists or registry absence could not be verified")


def get_status(request):
    try:
        with urllib.request.urlopen(request, timeout=30) as response:
            return response.status
    except urllib.error.HTTPError as error:
        return error.code


def check_registry(owner, version):
    for arch in ("amd64", "aarch64"):
        image = f"{owner.lower()}/gosungrow-addon-{arch}"
        query = urllib.parse.urlencode({"service": "ghcr.io", "scope": f"repository:{image}:pull"})
        auth = urllib.request.Request("https://ghcr.io/token?" + query)
        # Docker login credentials are supplied via CI environment, never argv/logs.
        credential = base64.b64encode((os.environ["GITHUB_ACTOR"] + ":" + os.environ["GITHUB_TOKEN"]).encode()).decode()
        auth.add_header("Authorization", "Basic " + credential)
        with urllib.request.urlopen(auth, timeout=30) as response:
            token = json.load(response)["token"]
        request = urllib.request.Request(f"https://ghcr.io/v2/{image}/manifests/{version}", method="HEAD",
                                        headers={"Authorization": "Bearer " + token,
                                                 "Accept": "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.v2+json"})
        require_absent(get_status(request))


def main():
    version = next(line.split(":", 1)[1].strip() for line in Path("addon/gosungrow/config.yaml").read_text().splitlines() if line.startswith("version:"))
    reachable = any(subprocess.run(["git", "merge-base", "--is-ancestor", "HEAD", f"origin/{branch}"],
                                  stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0 for branch in ("main", "master"))
    if not eligible(os.getenv("GITHUB_EVENT_NAME"), os.getenv("GITHUB_REF_TYPE"), os.getenv("GITHUB_REF_NAME"),
                    os.getenv("GITHUB_REF_PROTECTED"), version, reachable, os.getenv("VALIDATION_RESULT") == "success"):
        raise RuntimeError("production release requires a validated matching protected tag reachable from main/master")
    check_registry(os.environ["GITHUB_REPOSITORY_OWNER"], version)
    print("Production release policy and both registry absence checks passed")


if __name__ == "__main__":
    try:
        main()
    except Exception:
        # Upstream URLs, credentials and response payloads never enter diagnostics.
        raise SystemExit("Production release gate failed; no image publication authorized")
