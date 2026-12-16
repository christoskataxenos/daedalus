"""Exercise the compiled service twice with an isolated, synthetic database."""
import json
import sqlite3
import subprocess
import sys
import tempfile
import time
from pathlib import Path
from urllib.request import urlopen


def read(path):
    with urlopen("http://127.0.0.1:18763" + path, timeout=3) as response:
        return response.read()


with tempfile.TemporaryDirectory() as work:
    args = [sys.argv[1], "--port", "18763"]
    for first in (True, False):
        proc = subprocess.Popen(args, cwd=work)
        try:
            for _ in range(100):
                if proc.poll() is not None:
                    raise RuntimeError("Service stopped before readiness")
                try:
                    info = json.loads(read("/api/v1/status"))
                    break
                except OSError:
                    time.sleep(0.1)
            else:
                raise TimeoutError("Service did not start")
            assert info and b"<html" in read("/").lower()
            if first:
                path = Path(work) / "arachne/arachne.db"
                with sqlite3.connect(path) as db:
                    db.executemany("INSERT INTO scans (url, domain, status) VALUES ('https://example.invalid','example.invalid',?)",
                                   [('running',), ('completed',), ('failed',)])
                db.close()
            else:
                for index, expected in enumerate(['interrupted', 'completed', 'failed'], 1):
                    result = json.loads(read(f"/api/v1/scan/{index}"))
                    assert result["scan"]["status"] == expected, result["scan"]["status"]
        finally:
            proc.kill()
            proc.wait(timeout=5)
