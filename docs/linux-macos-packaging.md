# macOS packaging on Linux

`.github/workflows/macos-package.yml` compiles and packages both macOS
architectures on `ubuntu-24.04-arm`. Its final acceptance jobs run on real
Apple Silicon and Intel Macs. It does not replace the macOS regression
suite in `tests.yml` and does not publish releases.

The Linux helper job runs the repository's four original helper build
scripts inside iDroid/Xcode, and runs the existing Activity helper compiler
for both architectures. A tar artifact preserves executable modes. Action
and Xcode archive hashes are pinned in the workflow.

The helper tar is cached only by the exact workflow, helper sources,
server-Go sources and desktop toolchain configuration. An input change
invalidates it; final package/native acceptance is never cached.

`almapack -bundle-only -target darwin/arm64 -mac-helpers DIR` stages the
complete application, including the fetched target Node runtime, runtime
dependencies, workers, Go backend, Web UI and vendor tools. All architecture
and minimum macOS version checks still run. `-bundle-only` stops before
final signature verification, notarization and archive creation: the output
is an intermediate bundle, never a finished release. It rejects release
signing options and `-self-test` / `-dmg` combinations.

`-mac-helpers DIR` (or `ALMA_MAC_HELPERS_DIR`) requires this layout:

```
DIR/caltool/CalTool.app
DIR/simtool/SimTool.app
DIR/haptictool/HapticTool.app
DIR/computer-use/Alma Computer Use.app
DIR/activity-helpers/arm64/{alma-ocr,alma-input-monitor,alma-browser-tab}
DIR/activity-helpers/amd64/{alma-ocr,alma-input-monitor,alma-browser-tab}
```

Each Activity executable must have the exact `.swift` source beside it.
Missing explicit helpers fail instead of silently falling back to a
checkout app or omitting a helper. The ordinary macOS packager keeps its
existing behavior when these flags are absent.

The pinned Linux packaging Action signs the intermediate app with the
existing entitlements, then produces ZIP and DMG files.
External bundles keep Squirrel's script-only relaunch stand-in under
`Contents/Resources`, with a relative link at the original Frameworks path.
This lets cross-platform signing seal its bytes as resources while keeping
Electron's old update/relaunch entry functional. Native packaging without
`-bundle-only` keeps its existing framework layout.
`cmd/ci-macos-artifacts` uses Alma's own update feed and blockmap code for
the final bytes; `almapack -verify` validates that directory. Artifact
names use Alma's normal update naming. CI uses a distinct bundle identifier
and an invalid update endpoint so it does not become a production install.

Darwin cross installs do not execute npm lifecycle hooks: node-gyp-build
would try to load Mach-O on the Linux host, then fall back to compiling a
host addon. Platform packages and bundled prebuilds are installed directly;
better-sqlite3's Node-ABI-specific release is fetched with prebuild-install
without a compiler fallback. After pruning, every runtime `.node` and
`.dylib` must be Mach-O. The target Mac still performs the real load checks.

Real macOS acceptance verifies the final signature (including Node JIT
entitlements), target architecture, DMG mounting, all seven system helpers,
Web UI and vendor resources. The bundled Node loads SQLite and sqlite-vec,
draws through canvas, processes an image with sharp, imports ONNX and
transformers, loads Whisper, and starts a real PTY. Three isolated packaged
app self-tests start the bundled backend with eager Node, check all worker
bundles and Whisper, then stop their owned processes. The second round
disables Go's health route so the request must reach the real Node backend
through Go's proxy; Go-only readiness cannot satisfy that check. HOME, temporary
storage and ports are isolated; no existing Alma data or signing identity
is used.

The acceptance matrix uses the stable `macos-26` and `macos-26-intel`
runner labels. A hosted-runner acquisition failure is infrastructure failure;
it does not count as successful acceptance. The existing native regression
jobs remain independent, default to `macos-26-intel`, and retain macOS 15
runner choices for manual dispatch. No behavioral gate moves to Linux.

These CI artifacts use ad hoc signing. Developer ID signing, notarization,
Gatekeeper distribution acceptance, native UI behavior, Simulator runtime,
screen capture, accessibility and calendar permission flows remain separate
macOS validations. No local certificate or private signing key is uploaded.
