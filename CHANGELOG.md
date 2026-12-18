# Changelog

## 0.7.0

Syntha now lets you use a different LoRA adapter for each Splash model.

### New

- **LoRA for Splash.** Choose a cached Hugging Face adapter in Settings →
  Model. Syntha remembers the selection for each model and applies it on
  the next server start. Choose **Off** to return to the base model.

## 0.6.1

Syntha now moves your Lumilo profile automatically when you launch
the updated app.

### Improved

- **Profile migration.** Your settings, download queue and agent files
  move together from `~/Library/Application Support/Lumilo` to `Syntha`.
  Your API key stays in Keychain. Existing Syntha profiles need no action.
- **Conflicting profiles.** If both folders contain data, Syntha continues
  using Lumilo without merging or overwriting either profile. Back up both
  folders and move the destination aside while Syntha is closed to retry.

### Updating

Use Check in Settings or wait for the daily update. Restart when prompted.
Syntha 0.6.0 can also use the renamed folder.

## 0.6.0

Syntha now registers with macOS under its own bundle identifier,
`ru.kotuke.syntha`.

### Improved

- **Upgrades from Syntha and Lumilo.** Your settings, model downloads,
  agent data and existing API key stay in place. Automatic updates
  continue to use the same signing key and release channel.
- **Launch at login.** Syntha applies your saved preference to the new
  app identity on first launch. macOS may still list the old Lumilo entry.

### Updating

Use Check in Settings or wait for the daily update. Restart when prompted.
macOS may ask you to approve launch at login or allow Syntha to read your
existing Keychain item. If you deny key access, network serving stays off
until you allow access and restart. Versions before 0.6.0 cannot read new
keys created under the Syntha identifier.

## 0.5.2

The main panel and Settings now use solid cards in both light and dark
themes.

### Improved

- **Card backgrounds.** A solid background and a subtle border replace
  the Liquid Glass effect. The rounded corners, spacing and app icon
  stay the same.
- **Prefill speed.** The speed card now calls prompt processing “Prefill”
  in English and “Предзаполнение” in Russian. The calculation is unchanged.

### Updating

Open Settings in Syntha and click Check, or wait for the daily check.
Restart when prompted to use the new version.

## 0.5.1

See what Splash and llama.cpp are doing while your model loads.

### Improved

- **Elapsed time.** The Loading badge counts seconds until the server
  is ready, even when startup takes more than a minute.
- **One line for the current stage.** Each new stage slides up into view.
  With Reduce Motion on, the text changes immediately.
- **Splash** shows how long the weights took to load, memory used by
  experts and warm-up steps. The bar fills as those steps finish.
- **llama.cpp** shows tensor loading, layers on the GPU, KV cache setup,
  warm-up and slot initialization. Syntha runs the server with more
  detailed logging to read these stages.

The stages you see depend on the model and engine version. When the engine
reports no step count, the bar shows activity.

### Updating

Open Settings in Syntha and click Check, or wait for the daily check.
Restart when prompted to use the new version.

## 0.5.0

Lumilo is now Syntha. Look for the blue spark in Applications and the
monochrome spark in the menu bar. Your settings, models and API key stay
where they are.

### New

- **Thermal alerts.** Turn on “Warn when Mac gets hot” in Settings →
  General to get a notification when your Mac stays hot for 30 seconds
  or reaches a critical temperature. Syntha keeps the model running.
- **Shared N-gram tables in llama.cpp.** You can now download and run
  Qwen4 variants that share a table on disk. The model list shows how
  much memory the weights need and labels the table separately.

### Improved

- **One menu-bar icon for both engines.** The spark animates while a
  model loads or answers. Hover to check the engine and its state, or
  click to see memory use and generation speed.
- **Context and memory estimates.** Syntha recognizes Inkling 2 models
  and lets you select the full 986K context of Inkling 2 Mini. Estimates
  account for the layers in use and exclude tables streamed from disk.

### Updating from Lumilo

Use Check in Settings to update, or quit Lumilo and drag Syntha from
the disk image to Applications. An in-place update may keep the name
`Lumilo.app` in Finder.

**TensorFold support has ended.** If you selected TensorFold, Syntha
switches to Splash and drops pending TensorFold downloads from the queue.
Syntha supports Splash and llama.cpp.

## 0.4.2

One look for the engine choice, and an icon that shows when it works.

### Improved

- **The icon moves by default.** The engine's logo in the menu bar
  pulses while a model loads and breathes while it answers; until now
  it only did with Settings → Menu bar → Animate the icon on, and a
  loading engine looked like a stopped one. Reduce Motion in the system
  still keeps it still, and the switch turns it off.
- The engine list under the header marks the running engine with a
  check on its logo, as Settings does, instead of a check beside it.

### Updating

Lumilo 0.2.0 and later download this version by themselves within a day
and offer to restart; the Check button in Settings finds it at once.
Version 0.1.0 cannot update itself: run
`brew upgrade --cask --greedy kotuke/tap/lumilo`.

## 0.4.1

The menu-bar icon holds still while a model loads, and the speed card
keeps a request between two answers of an agent.

### Fixed

- At the end of each pulse while a model loaded, the engine's logo in
  the menu bar grew a little and moved. It now keeps its size and place.
- The live line of the speed card (the speed now, its change to the
  average and the token count) no longer drops back to the average for a
  moment between two requests: it keeps the request that ended for 15
  seconds, as the menu-bar number does, or until the next one starts.

### Updating

Lumilo 0.2.0 and later download this version by themselves within a day
and offer to restart; the Check button in Settings finds it at once.
Version 0.1.0 cannot update itself: run
`brew upgrade --cask --greedy kotuke/tap/lumilo`.

## 0.4.0

A new look: the menu bar shows the engine you run, and Settings reads
like System Settings.

### New

- **The engine's logo in the menu bar.** The icon is the running engine's
  logo, in one colour like the system's own icons, so macOS tints it for
  the menu bar, a selected item and Increase Contrast. It fades when the
  server stops, pulses while the model loads and breathes while it
  answers; a badge at its corner shows a pause when the model sleeps,
  "!" when something fails and an arrow when the engine is not
  installed. The speed or memory beside it is set like the menu-bar
  clock.
- **The icon alone.** Settings → Menu bar → Show speed and memory turns
  the number beside the icon off.

### Improved

- **Settings in groups.** Engine, the model, Server, Menu bar, General
  and Updates, each under its title, with rows of one height. Updates
  gathers Lumilo, the engine and model updates; each row shows its
  version, or what the check found, under the name. The chosen engine
  has a check on its logo. The host names only a tunnel needs fold away
  under "Tunnel or forwarded port", and the notes are shorter.
- **macOS 26 controls.** Capsule buttons, segments and chips, pop-up
  buttons without frames, round header buttons, switches in the system
  accent; in the dark theme the controls are lighter than the cards.
- The model-updates chip left the main screen: the switch is in
  Settings → Updates.

### Updating

Lumilo 0.2.0 and later download this version by themselves within a day
and offer to restart; the Check button in Settings finds it at once.
Version 0.1.0 cannot update itself: run
`brew upgrade --cask --greedy kotuke/tap/lumilo`.

## 0.3.3

Models and engines changed outside Lumilo show up without a restart.

### Improved

- **The lists keep up with the disk.** Opening the panel looks for the
  engines and models again, and while it is open the model list is
  re-read every 3 seconds. A model pulled with the engine's own command
  or an engine removed with Homebrew shows so at once, not after Lumilo
  restarts.
- **A refresh button** beside "Add model…" in the model list looks again
  at once.

### Updating

Lumilo 0.2.0 and later download this version by themselves within a day
and offer to restart; Settings → Check for updates finds it at once.
Version 0.1.0 cannot update itself: run
`brew upgrade --cask --greedy kotuke/tap/lumilo`.

## 0.3.2

A Splash model whose drafter is gone gets it back in one click.

### Fixed

- When Splash cannot start a model offline because its DFlash2 drafter is
  missing from the Hugging Face cache, the error card names the drafter
  instead of saying the model files are not found, and **Download draft
  model** fetches it. The drafter comes at the version the model was
  installed with, and the model itself is not updated, so “Check for model
  updates” can stay off.

### Updating

Lumilo 0.2.0 and later download this version by themselves within a day
and offer to restart; Settings → Check for updates finds it at once.
Version 0.1.0 cannot update itself: run
`brew upgrade --cask --greedy kotuke/tap/lumilo`.

## 0.3.1

Close speeds stand apart on the chart, and a Splash error names what is
missing.

### Improved

- The speed chart starts below the slowest request, not at zero, so
  requests of close speeds differ at a glance. Its range glides when a new
  request is the slowest or the fastest.

### Fixed

- When Splash cannot start a model offline, the error card quotes the
  error that names the missing files, such as a speculative-decoding
  drafter gone from the Hugging Face cache, not the notice that Splash
  installs the model from that cache.

### Updating

Lumilo 0.2.0 and 0.3.0 download this version by themselves within a day
and offer to restart; Settings → Check for updates finds it at once.
Version 0.1.0 cannot update itself: run
`brew upgrade --cask --greedy kotuke/tap/lumilo`.

## 0.3.0

The speed card shows the request in progress as it runs. This is the
first version that reaches you as an automatic update.

### Improved

- **A live speed card.** While a request runs, the card leads with its
  speed against the average ("47 tok/s now ↑ 7%") and counts its tokens.
  The number, its bar and the count glide between the server's readings,
  as the menu bar does, instead of jumping once a second.
- **An average line on the chart.** A dashed line at the average speed
  shows which requests were faster or slower than usual.
- The bar of the request in progress stands at its real speed instead of
  growing in a loop.
- "Almost full" under memory starts with a capital letter and stands on
  the line of the size beside it.

### Updating from 0.2.0

Lumilo 0.2.0 downloads this version by itself within a day and offers to
restart; Settings → Check for updates finds it at once. Version 0.1.0
cannot update itself: run `brew upgrade --cask --greedy kotuke/tap/lumilo`.

### Updating from 0.1.0

Version 0.1.0 cannot update itself, and Homebrew skips apps that update
themselves in a plain `brew upgrade`. Update it once with
`brew upgrade --cask --greedy kotuke/tap/lumilo`, or download the disk
image below.

## 0.2.0

Lumilo now keeps itself up to date, runs a third engine, TensorFold, and
opens coding agents against every engine.

### New

- **Lumilo updates itself.** It checks its releases once a day, downloads a
  new version in the background and checks its signature. A dot on the
  Settings button says the version is ready. The restart asks first while
  the server runs or a model downloads, and the new version starts them
  again. Settings shows Lumilo's version, checks for updates and turns the
  automatic download off.
- **TensorFold**, the native server for MLX checkpoints, is the third
  engine. Lumilo installs it with Homebrew, downloads its models into the
  Hugging Face cache and unloads the model when idle. Qwen3.8-27B comes with
  its DFlash2 drafter, on by default and off in the model's settings. With
  the context on Auto, Lumilo serves the largest that fits in memory (64K or
  128K for Qwen3.8-27B on 48 GB) instead of TensorFold's own 32K.
- **Coding agents for every engine.** Claude Code, Codex, OpenCode and Pi
  also open against llama.cpp and TensorFold, without changes to the agents'
  own settings. Claude Code's button is off while the context is under the
  100K it needs, Pi's under 64K.
- **Pause downloads.** Pause a model download from its row and resume it
  later from what it fetched.
- **Models already on this Mac.** Splash's model list shows models found in
  the Hugging Face cache, for example downloaded for llama.cpp, and adds one
  from those files in seconds.
- **Install with Homebrew:** `brew install --cask kotuke/tap/lumilo`.

### Improved

- The server card shows the context the server serves beside the address
  ("↔ 64K"). A click opens Settings, where the context row blinks twice.
- The speed in the menu bar glides instead of jumping and stays while an
  agent runs its tools between answers. A request's bar in the chart is its
  whole speed.
- Settings' lists are as wide as their longest item, so a drafter's name
  shows whole.
- The engine menu keeps 2 pt between rows, so a highlighted row never
  touches the next one.

### Updating from 0.1.0

Version 0.1.0 cannot update itself. Update it once with
`brew upgrade --cask kotuke/tap/lumilo`, or download the disk image below.
From 0.2.0 on, Lumilo updates itself.

## 0.1.0

The first release: a menu-bar panel for the LLM engines on your Mac.

- Runs [Splash](https://github.com/incoai/splash) or
  [llama.cpp](https://github.com/ggml-org/llama.cpp): start, stop and
  restart the server, with the reason when a start fails.
- Shows memory against the engine's budget, the generation speed, time to
  first token and the last 20 requests, also in the menu-bar icon.
- Gets models from Hugging Face: search as you type, see whether a variant
  fits in memory, download beside a running server, resume after a quit,
  delete with the space it frees.
- Opens Claude Code, Codex, OpenCode or Pi pointed at the local Splash
  server, in Terminal, Ghostty or Rex.
- Installs and updates the engine with Homebrew.
- Network access only with an API key, kept in the Keychain.
- English, Russian, German, French, Spanish, Japanese, Chinese (Simplified)
  and Arabic.

Requires macOS on Apple silicon (Splash needs macOS 26.4 or later) and
Homebrew. Signed with Developer ID and notarized by Apple.
