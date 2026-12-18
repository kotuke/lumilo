<div align="center">

<img src="docs/images/icon.png" alt="Syntha app icon" width="128" height="128">

# Syntha

**Run local language models from your Mac’s menu bar.**<br>
Choose a model that fits in memory, start Splash or llama.cpp,
and connect your coding agent to the local server.

[![CI](https://github.com/kotuke/syntha/actions/workflows/ci.yml/badge.svg)](https://github.com/kotuke/syntha/actions/workflows/ci.yml)
![macOS on Apple silicon](https://img.shields.io/badge/macOS-Apple%20silicon-black?logo=apple)
![Engines: Splash and llama.cpp](https://img.shields.io/badge/engines-Splash%20%C2%B7%20llama.cpp-f26b4f)
![8 languages](https://img.shields.io/badge/languages-8-4b6bfb)
![Signed with Developer ID and notarized](https://img.shields.io/badge/Developer%20ID-signed%20%26%20notarized-1f6feb?logo=apple)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/hero-dark.png">
  <img src="docs/images/hero-light.png" alt="Syntha panels: llama.cpp serving Qwen3.8-27B while Qwen3.6-35B-A3B downloads, Splash generating with Qwen3.8-27B and its DFlash2 draft, Splash looking up a model's variants on Hugging Face">
</picture>

</div>

Syntha (formerly Lumilo) manages [Splash](https://github.com/incoai/splash)
and [llama.cpp](https://github.com/ggml-org/llama.cpp) on Apple silicon.
Click the spark in the menu bar to see how much memory your model uses
and how fast it generates tokens. You can download another model from
Hugging Face while the current one serves requests.

Switch engines in Settings. Syntha runs one engine at a time and can
install or update it for you. Support for [mlx-serve](https://github.com/ddalcu/mlx-serve)
and [oMLX](https://github.com/jundot/omlx) is planned.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/demo-dark.gif">
    <img src="docs/images/demo-light.gif" width="379" alt="Syntha starts Splash with Qwen3.8-27B. The model loads and each request extends the speed line in the panel.">
  </picture>
</p>

[Download the latest release](https://github.com/kotuke/syntha/releases/latest)

> **Unofficial.** Syntha is an independent project. It is not affiliated with,
> endorsed by, or supported by the authors of Splash or any other engine it
> controls. Engine names and logos belong to their owners.

## Highlights

- **One click to serve.** Start, stop and restart the server; see whether it
  is loading, ready, generating or unloaded, and why a start failed.
- **Live numbers.** Memory against the engine's budget, tokens per second,
  time to first token and a chart of the last 20 requests in the panel.
- **Models from Hugging Face.** Search as you type, see each variant's size
  and whether it fits in memory, download beside a running server, delete
  with the space it frees.
- **Coding agents.** Claude Code, Codex, OpenCode or Pi in Terminal, Ghostty
  or Rex, already pointed at the local server of any engine.
- **Private by default.** The server listens on this Mac only; network access
  needs an API key, kept in the Keychain.
- **Native and translated.** Light and dark themes, eight languages and
  a right-to-left layout for Arabic.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/features-dark.png">
  <img src="docs/images/features-light.png" alt="First-run model suggestions, Splash's model list with image input and a DFlash2 draft, llama.cpp open to the network with an API key, the delete dialog">
</picture>

## In the menu bar

Syntha’s monochrome spark stays in the menu bar when you switch engines.
Hover over it to see the engine name and state. It breathes while the model
answers, pulses while it loads and fades when it stops. A badge in its corner
shows a pause when the model sleeps, "!" when it fails and an arrow when the
engine is not installed. Open the panel to see memory use and
generation speed. The icon animates by default. To keep it still, turn off
“Animate the icon while busy” in Settings → Menu bar. The system’s Reduce Motion
setting also keeps it still.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/menubar-dark.png">
  <img src="docs/images/menubar-light.png" alt="The menu-bar icon: generating, ready, loading, unloaded when idle, stopped, failed to start">
</picture>

## Thermal alerts

Turn on “Warn when Mac gets hot” in Settings → General and allow notifications
from Syntha in macOS. Alerts are off by default. While an engine runs, Syntha
warns after 30 continuous seconds at the system’s serious thermal state and
immediately at critical, even if it already warned at serious. Five continuous
minutes at nominal or fair allow a new round of alerts. Syntha does not pause
generation or change the model.

## Light and dark

The panel follows the system theme, or the one you switch to in its header.

<img src="docs/images/themes.png" alt="The same llama.cpp panel with the list of the three engines open, in the light and the dark theme">

## Languages

English, Russian, German, French, Spanish, Japanese, Chinese (Simplified) and
Arabic. Syntha follows the system language, or the one you pick in Settings.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/languages-dark.png">
  <img src="docs/images/languages-light.png" alt="The Syntha panel in eight languages, under Splash and llama.cpp">
</picture>

## Install

Upgrading from Lumilo? Use Check in Settings, or quit Lumilo before
installing Syntha from the disk image. An in-place update can keep the
name `Lumilo.app` in Finder.

On first launch, Syntha renames `~/Library/Application Support/Lumilo`
to `Syntha` in the same folder. This moves the complete profile, including
settings, download state and agent files. If the destination contains data or
the rename fails, Syntha keeps using the original folder without merging
profiles. A symlink to a legacy profile stays in place. To finish a
conflicting migration, quit Syntha and back up both folders before moving
the destination aside. The next launch retries the move.

Syntha 0.6.0 can open the renamed profile directly. To return to Lumilo,
quit Syntha and rename the folder back if the old name is free.
Syntha uses `ru.kotuke.syntha` and reuses an existing API key under
`ru.kotuke.lumilo` if there is no Syntha key. macOS may ask for access
to that key or approval to open Syntha at login. If you deny key access,
network serving stays blocked until you grant access and restart Syntha.
The update channel and signing key are unchanged. Versions before 0.6.0
cannot see keys created under the new identifier.

1. Download the `.dmg` from the
   [latest release](https://github.com/kotuke/syntha/releases/latest).
2. Open it and drag the app to Applications.
3. Open the app. Its icon appears in the menu bar. If no engine is installed,
   the panel offers to install it with Homebrew.

Published releases are signed with Developer ID and notarized by Apple.
To verify the installed release, use its name in Applications (replace
`Syntha.app` with `Lumilo.app` for older releases).

```bash
spctl --assess --verbose /Applications/Syntha.app
```

Look for `accepted` and `source=Notarized Developer ID`.

## All features

- **Server control.** Start, stop and restart the server with the selected
  model. Syntha runs it as a child process in its own process group and
  stops it when you quit. A server started elsewhere (for example in a
  terminal) is detected and shown as running outside the panel.
- **State at a glance.** The menu-bar icon shows the active engine’s state.
  The panel shows loading, ready, generating, unloaded,
  not responding, stopping and error states, with the reason and the last
  log line when a start fails (port in use, missing model, not enough
  memory). Beside the address, a chip shows the model's context ("↔ 64K"):
  the server's while it runs, else the one chosen in Settings.
- **Model loading.** The badge counts elapsed seconds, even after a minute.
  One line below the bar shows the latest stage reported by the engine.
  Each new stage slides up into view unless Reduce Motion is on. Splash
  reports weight loading, expert memory and warm-up steps. The bar fills
  as those steps finish. For llama.cpp, Syntha runs `llama-server` with
  `-lv 4` to show tensor loading, layers on the GPU, KV cache setup,
  warm-up and slot initialization. This also makes the server log more
  verbose. Without a step count, the bar shows activity. File downloads
  have their own progress indicator.
- **Metrics.** Memory against the engine's budget, conversation state on
  disk, average speed over the last 10 requests, time to first token and
  prefill speed (input tokens processed per second). A chart at the bottom
  of the card shows the last 20 requests, with a dashed line at the average.
  Hover over a point to see that request's speed. While a request runs, the
  card shows its live speed with the average beside it ("47 tok/s, now ·
  average 44") and a point at its end of the line.
- **Unload and reload** the model weights without stopping the server, and
  unload automatically when idle. llama.cpp unloads only when idle.
- **Models.** Pick an installed model, or add one by its Hugging Face name
  (`owner/repo:variant`). Changes made outside Syntha show up on their own:
  opening the panel looks for the engines and models again, and while it is
  open the model list is re-read every 3 seconds; the refresh button beside
  "Add model…" looks again at once. Each model shows the size it takes in
  memory; a model whose N-gram table the engine reads from the disk
  (Qwen4-35B-A3B) marks the table's size with a disk icon, and
  pointing at the mark tells the model's size on the disk. It downloads in the model list, apart from the
  server, which keeps serving its model: a progress bar with the speed and
  the time left, Pause and Cancel buttons, the reason and Retry or Remove
  when it fails. A paused download shows "Paused" with what it fetched,
  Resume and Remove. Several downloads queue: one runs per engine, the others wait as
  "Queued". Downloads that did not finish survive quitting Syntha
  (`downloads.json` beside the settings) and show as "Paused" with what they
  fetched, Resume and Remove; nothing starts on its own at launch. A switch
  to another engine pauses its downloads, and an engine update holds them
  and goes on after. llama.cpp resumes a file from its partial
  blob (Range, then a SHA-256 or Git blob check); Splash's installer keeps finished files but fetches
  an unfinished one again. It can be picked once it is installed. Under
  Splash the list also shows the models "Already on this Mac": GGUFs in the
  Hugging Face cache that Splash serves but has not installed, as llama.cpp
  downloads them. Add installs one from those files and fetches only what
  is missing (the vision projector, the DFlash2 draft). The
  trash button of a model deletes it from the disk after a confirmation
  that says how much it frees; it stops the server first when the server
  runs that model, and keeps files another installed model shares (the
  draft of a model family, a vision projector). The dialog warns when the
  files are in the Hugging Face cache, which other apps may read too. A GGUF repository without a
  vision projector downloads for text only on Splash, which refuses it with
  image input; a model that fails for that reason starts for text only in
  one click. A Splash model whose DFlash2 draft is gone from the Hugging Face
  cache fails offline with a card that names the draft and downloads it in
  one click, at the commit the model was installed with, so the model itself
  is not updated. The field
  completes as you type: from two letters it lists matching Hugging Face
  repositories by downloads (GGUF ones for llama.cpp; GGUF and MLX ones of
  the architectures Splash runs for Splash, an MLX one added as
  `owner/repo`), and after a GGUF repository and
  `:` it lists the variants with their sizes, 4-bit first, and warns when one
  does not fit in memory. A split GGUF whose last part is the repository's
  shared n-gram table (`ngram/`, Qwen4-35B-A3B) is offered with that
  table, which counts in the download but, read from the disk, not in
  memory; so does the table inside an MLX checkpoint (Splash). Splash links
  the table in as the split's last part; llama.cpp (1.0.0 or later) gets it
  by `--ple`, from the folder where the download leaves it. Arrows move, Enter or Tab take, Esc closes; it says
  when nothing was found, when a repository has no variant the engine runs,
  and when Hugging Face is unreachable (the field still works without the
  list). With no model
  yet, the panel suggests Qwen3.8-27B and Qwen3.6-35B-A3B, with their sizes
  and whether they fit in memory.
- **Agents.** One click opens a terminal (Terminal, Ghostty or Rex; pick it in
  Settings) with Claude Code, Codex, OpenCode or Pi pointed at the local server.
  Splash launches them itself; for llama.cpp Syntha passes the
  server, the model and the key in the environment and the command line, and
  leaves the agents' own configuration files alone (Pi gets a provider
  extension in Syntha's folder, `~/Library/Application Support/Syntha/agents` or the existing `Lumilo/agents`). Claude Code needs a
  context of 100K tokens or more and Pi 64K: against a smaller one the button is off and
  its tooltip says so.
- **Install and update** the engine through Homebrew. Syntha checks for a new
  version once a day and updates only when you click.
- <a id="updates"></a>**Updates of Syntha.** Syntha checks its GitHub releases
  once a day, downloads a new version in the background and checks its
  signature; the running app stays as it is. A dot on the Settings button
  says the version is ready, and Settings restarts into it. When the server
  runs or a model downloads, the restart asks first, and the new version
  starts the server again with the same model and resumes the downloads.
  Turn the automatic download off in Settings to install each version with a
  click. A build of your own never downloads by itself: it has no stapled
  notarization ticket, and Syntha offers its updates instead. A copy that
  cannot replace itself (in a folder you cannot write to, or opened from the
  disk image) directs you to GitHub for the latest version.
- **LoRA adapters (Splash).** In Settings → Model, choose **LoRA** to load
  a PEFT adapter from the local Hugging Face cache. Select an adapter trained
  for the base model. Splash checks compatibility at startup. Syntha remembers
  the selected snapshot separately for each model and quantization. Restart
  the server to apply a change. Choose **Off** to run without the adapter.
  If the snapshot is removed, select a replacement or turn LoRA off.
- **Settings,** in groups as in System Settings. Engine. The model: context
  size (Auto, 32K to 1024K up to the model's native window, that window
  itself when it is no such size, as Inkling 2 Mini's 986K, or any other up
  to the most Splash serves the model's family, YaRN included), image input and draft, per model of each engine, with what it needs in
  memory. A table the engine reads from the disk (the PLE n-gram table of
  Qwen4-35B-A3B) counts only as Splash's row cache, and not at all under
  llama.cpp, which maps the file. Server: access from
  this computer or from the network, port, idle unload, API key (kept in the
  macOS Keychain; the network access never starts without one) and the
  allowed host names a tunnel needs (Splash). Menu bar: icon animation.
  General: language, terminal for agents, launch at login, thermal alerts.
  Updates: Syntha and the engine, each
  with its version and a check, automatic downloads, model updates (off
  starts the server offline).
- **Look.** The panel and Settings use solid backgrounds for cards. The
  theme follows the system until you pick one with the header button.
- **Languages.** English, Arabic, Chinese (Simplified), French, German,
  Japanese, Russian and Spanish. Arabic uses a right-to-left layout. See
  [Translations](#translations).

## Requirements

- macOS on Apple silicon. Splash itself needs macOS 26.4 or later.
- [Homebrew](https://brew.sh) to install the engine.

## Build

Syntha is written in Go with [MyGo](https://github.com/egoist/mygo).

```bash
go tool mygo dev        # run a development build that restarts on change
CGO_ENABLED=0 go test ./...
go tool mygo vet .
python3 scripts/build-app.py  # build/darwin-arm64/Syntha.app
```

Test the server lifecycle, Homebrew and the login item from the built app in
`/Applications`: `mygo dev` runs the app with your shell's environment and
kills its process group on every rebuild.

The screenshots use sample data from the panel tests. The demo GIFs use
frames from `TestDemo`. After building the app, refresh the icon and render
both themes with Pillow and ffmpeg installed.

```bash
sips -s format png build/darwin-arm64/Syntha.app/Contents/Resources/AppIcon.icns --out docs/images/icon.png
python3 scripts/readme-images.py
```

Use `scripts/build-app.py` for update-compatible bundles. It builds a
temporary copy of MyGo that adds a relative symlink
from `Contents/MacOS/Lumilo` to `Syntha` before signing. Older updaters
relaunch the original executable path and keep the outer folder name
`Lumilo.app`. The packaged app also keeps the legacy single-instance
socket so older versions cannot write the same profile concurrently.
The Go module cache is unchanged.

A release build is signed with Developer ID, its disk image notarized and its
update archive signed: `scripts/setup-release-signing.sh` sets up the
certificate and keys once, then `scripts/release.sh` builds. It packs the
app again into a disk image with an arrow to Applications
(`scripts/make-dmg.sh`, background drawn by `packaging/dmg.py`); Finder lays
its window out, so the first run asks to let the terminal control Finder.
With `-upload` it also puts an install line at the top of the release's
notes (`scripts/release-notes.sh`): the release lists the update archive,
the deltas and the manifest beside the disk image, and they are for
Syntha's own updates.
The release scripts use the `syntha-notary` profile and the
`Syntha update key` login Keychain item. Keep an encrypted backup of
`~/.config/syntha/update-keys/` off this Mac. On a new Mac, restore
`mygo-update.key` there with mode 600 before running the setup script.
The wizard verifies the backup against `updates.publicKey` in `mygo.json`
before importing a missing item. Never generate a replacement key for
an existing release channel. Installed copies trust the original key.

A live test against a real Splash server (it loads a model) runs with:

```bash
CGO_ENABLED=0 go test -tags live -run 'TestLive$' -v -timeout 20m ./internal/core/
```

`TestLiveUpdate` upgrades the installed engine through Homebrew while a
server runs and checks that it restarts on the new version. It changes
your system, so it runs only with `SYNTHA_LIVE_UPDATE=1` and only when an
update exists.

## Translations

English and Russian are written by the author. The other languages
(Arabic, Chinese, French, German, Japanese, Spanish) were translated
without a review by native speakers, so some phrases may read awkwardly
or be wrong. If you spot one, please
[open an issue](https://github.com/kotuke/syntha/issues/new) or send a pull
request: the strings are in `locales/<language>.json`.

## Architecture

| Package | Role |
| --- | --- |
| `internal/engine` | The contract. `Engine`: `Info()` (ID, name, logo, capabilities, suggestions, model search, agents), `Installer()`, models, the serve command (context size, download on start), the optional `Downloader` (download apart from the server), output parsing, failure classes, download meter, probing, release and restore, agent commands. `Installer`: `Describe()` (method, size on disk, commands, prerequisite), `Detect`, `Install`, `Upgrade`, `Latest`, `ReleaseNotesURL`. The memory estimate (`Estimate`, `Judge`) |
| `internal/engines/enginekit` | What engines share: the local HTTP request with a bearer key, the Prometheus text parser, executable lookup at Homebrew paths, the child environment, embedded logos (agents and model makers such as Qwen), release feeds (GitHub, Homebrew formula API), the Hugging Face hub cache and its download meter, and `Homebrew`, the installer of an engine with a Homebrew formula |
| `internal/engines/splash` | The Splash implementation. Everything specific to Splash lives here: formula, lock files, log lines, metric names, error texts |
| `internal/engines/llamacpp` | The llama.cpp (`llama-server`) implementation: GGUF models from the Hugging Face cache, `/health`, `/props` and `/metrics`, log lines, error texts, suggestions |
| `internal/core` | The engine-agnostic supervisor. It installs and updates engines through their `Installer`, runs the server, switches engines, runs model downloads apart from the server (`DownloadModel`, `View.Downloads`), polls the server, keeps the speed history and publishes a `View` |
| `internal/appupdate` | Syntha's own updates: the daily check of the release feed (`mygo.Updater`), the background download and install, the state the panel shows |
| `internal/panel` | The panel and settings screens, drawn from a `View` |
| `internal/trayicon` | The menu-bar icon |
| `internal/settings`, `internal/terminal` | Settings file, Terminal launcher |
| `locales`, `internal/format` | Message catalogs and locale-aware number formatting |

The app icon is `AppIcon.icon`, an Icon Composer document (`macos.icon`
in `mygo.json`). The glass shape uses a blue gradient on a light
background in light mode and pale blue on near-black in dark mode.
`mygo build` compiles it with Xcode 26 or later. Earlier
versions could set another icon in Finder metadata at the bundle root;
`internal/appicon` clears it once at launch when the settings still name
one (`app_icon`).

### Adding an engine

1. Create a package under `internal/engines/` with a type that implements
   `engine.Engine`. Build its `engine.Info` once in `New`.
2. Give it an `engine.Installer`. An engine with a Homebrew formula uses
   `enginekit.Homebrew` with its formula, size, executable paths
   (`enginekit.StdBins`), a version reader and a release feed
   (`enginekit.GitHubLatest`, `enginekit.FormulaLatest` or
   `enginekit.TapFormulaLatest`). An engine
   installed another way (pip or uv, a downloaded binary) implements its
   six methods itself and says what it needs first in
   `InstallInfo.Prerequisite`, with a new `engine.InstallMethod`. The
   supervisor needs no change for it, but the install, update and engine
   switch texts of the panel and the catalogs name Homebrew today: a new
   method needs its own wording there.
3. Take the shared parts from `enginekit`: `Request` and `LocalClient` for
   the server's HTTP API, `ParseProm` for its metrics, `Environ` for the
   child environment, `MustFile` for embedded logos, `ChatURL`.
4. Download models apart from the server: implement `engine.Downloader`
   (`Download` with progress, `DropPartial`). A cancelled `Download` keeps
   what it fetched for a resume (the core queues, pauses and persists the
   jobs); `DropPartial` runs only when the user removes a job, and only while
   no other download of the engine runs. Splash runs its own model
   installer (`install/models.py … prepare`, the step `splash serve` runs
   before it serves); llama.cpp's files are fetched by Syntha into the
   Hugging Face hub cache in the layout `llama-server -hf` reads
   (`enginekit.HubDownload`: resume, SHA-256 or Git blob check, atomic
   rename). An
   engine without it downloads on the server's start instead: then
   `WatchDownload` returns a meter of the bytes fetched so far
   (`enginekit.HubMeter` for the hub cache) and `EventDownloading.Bytes` is
   the size it fetches, when the engine says it. An engine that keeps its
   own copy of models can offer the files another engine downloaded:
   `engine.Adopter` lists them, and `Download` of the ID installs one
   (Splash assembles a GGUF of the hub cache).
5. Add it to the engine list in `app.go`.
6. Test it against responses and output recorded from the real server, as
   `internal/engines/splash/testdata` and `internal/engines/llamacpp/testdata`
   do. For an engine installed with Homebrew, the supervisor and the panel
   need no change.

## License

MIT — see [LICENSE](LICENSE). Third-party material is listed in
[THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
