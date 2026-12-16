#!/usr/bin/env python3
"""Build Syntha with the relaunch path used by installed Lumilo versions."""
import os
import shutil
from pathlib import Path
import subprocess
import sys
import tempfile

# MyGo v0.6.3 relaunchNow executes the original path after swapping the
# bundle. Add an alias before signing, notarization and update packaging.
# A temporary module replacement only changes the build tool for this invocation.
module = subprocess.check_output(
    ["go", "list", "-m", "-f", "{{.Dir}}", "github.com/egoist/mygo"], text=True
).strip()
source = Path(module) / "cmd/mygo/bundle.go"
code = source.read_text()
anchor = '\ticonFile := ""'
if code.count(anchor) != 1:
    sys.exit("Review MyGo writeBundle before building updates for Lumilo")
alias = '''	if err := os.Symlink(name, filepath.Join(contents, "MacOS", "Lumilo")); err != nil {
		return "", err
	}
'''
with tempfile.TemporaryDirectory() as tmp:
    tool = Path(tmp) / "mygo"
    shutil.copytree(module, tool, copy_function=shutil.copyfile)
    (tool / "cmd/mygo/bundle.go").write_text(code.replace(anchor, alias + anchor))
    # MyGo keys the instance socket by bundle ID and name. Share the
    # old socket even when both releases are installed side by side.
    lock = tool / "single_instance.go"
    key = r'return info.Identifier + "\n" + name'
    body = lock.read_text()
    if body.count(key) != 1:
        sys.exit("Review MyGo singleInstanceKey before building Syntha")
    lock.write_text(body.replace(key, r'''if info.Identifier == "ru.kotuke.syntha" {
            return "ru.kotuke.lumilo\n" + name
        }
        ''' + key))
    mod = Path(tmp) / "build.mod"
    shutil.copyfile("go.mod", mod)
    shutil.copyfile("go.sum", mod.with_suffix(".sum"))
    subprocess.run(["go", "mod", "edit", "-modfile", str(mod),
                    f"-replace=github.com/egoist/mygo={tool}"], check=True)
    os.environ["GOFLAGS"] = (os.getenv("GOFLAGS", "") + f' "-modfile={mod}"').strip()
    sys.exit(subprocess.call(["go", "tool", "-modfile", str(mod),
                              "mygo", "build", *sys.argv[1:]]))
