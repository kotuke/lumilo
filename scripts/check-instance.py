"""Check that packaged Syntha hands off to the pre-migration MyGo socket."""
import hashlib
import os
from pathlib import Path
import socket
import subprocess
import sys
import tempfile

with tempfile.TemporaryDirectory(dir="/tmp") as tmp, socket.socket(socket.AF_UNIX) as listener:
    digest = hashlib.sha256(b"ru.kotuke.lumilo\nLumilo").hexdigest()[:12]
    listener.bind(f"{tmp}/mygo-{os.getuid()}-{digest}.sock")
    listener.listen()
    listener.settimeout(10)
    exe = Path(sys.argv[1]) / "Contents/MacOS/Syntha"
    with subprocess.Popen([exe], env=dict(os.environ, XDG_RUNTIME_DIR=tmp, HOME=tmp)) as app:
        try:
            conn, _ = listener.accept()
            with conn:
                conn.settimeout(5)
                if not conn.recv(4096):
                    sys.exit("No handoff from Syntha")
            if app.wait(timeout=5):
                sys.exit("Second instance failed")
        finally:
            if app.poll() is None:
                app.kill()
