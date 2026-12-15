#!/usr/bin/env python3
"""Build Syntha with the relaunch path used by installed Lumilo versions."""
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
    mod = Path(tmp) / "build.mod"
    shutil.copyfile("go.mod", mod)
    shutil.copyfile("go.sum", mod.with_suffix(".sum"))
    subprocess.run(["go", "mod", "edit", "-modfile", str(mod),
                    f"-replace=github.com/egoist/mygo={tool}"], check=True)
    sys.exit(subprocess.call(["go", "tool", "-modfile", str(mod),
                              "mygo", "build", *sys.argv[1:]]))
