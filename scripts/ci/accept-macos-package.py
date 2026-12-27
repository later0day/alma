"""Real macOS acceptance of the complete Linux-built package, without a GUI."""
import hashlib
import json
import os
from pathlib import Path
import plistlib
import signal
import socket
import subprocess
import sys
import time
import zipfile

root = Path(sys.argv[1]).resolve()
proof = root / 'acceptance'
proof.mkdir(parents=True, exist_ok=True)
checks = []


def sha256(path):
    value = hashlib.sha256()
    with path.open('rb') as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b''):
            value.update(chunk)
    return value.hexdigest()


def run(args, label, env=None, cwd=None, timeout=120):
    proc = subprocess.Popen([str(a) for a in args], stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE, env=env, cwd=cwd, start_new_session=True)
    try:
        stdout, stderr = proc.communicate(timeout=timeout)
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGKILL)
        stdout, stderr = proc.communicate()
    item = {'name': label, 'code': proc.returncode,
            'stdout': stdout.decode(errors='replace'), 'stderr': stderr.decode(errors='replace')}
    checks.append(item)
    (proof / 'checks.json').write_text(json.dumps(checks, indent=2))
    if proc.returncode:
        raise RuntimeError(f'{label} exited {proc.returncode}: {item["stderr"][-3000:]}')
    print(f'PASS {label}', flush=True)
    return stdout


def main():
    for line in (root / 'SHA256SUMS').read_text().splitlines():
        expected, relative = line.split(None, 1)
        target = (root / relative).resolve()
        assert target.is_relative_to(root), relative
        assert sha256(target) == expected, relative
    archives = list(root.glob('*.zip'))
    images = list(root.glob('*.dmg'))
    assert len(archives) == len(images) == 1
    with zipfile.ZipFile(archives[0]) as archive:
        assert all(not Path(n).is_absolute() and '..' not in Path(n).parts for n in archive.namelist())
    run(['/usr/bin/ditto', '-x', '-k', archives[0], proof / 'unpacked'], 'unpack-final-zip')
    app = proof / 'unpacked/Alma.app'
    info = plistlib.loads((app / 'Contents/Info.plist').read_bytes())
    assert info['CFBundleIdentifier'] == 'dev.alma.ci.full', info
    version = info['CFBundleShortVersionString']
    arch = os.environ.get('TARGET_ARCH', 'arm64')
    cpu = {'arm64': 'arm64', 'amd64': 'x86_64'}[arch]
    ui = app / 'Contents/MacOS/Alma'
    server = app / 'Contents/Resources/alma-server'
    node = server / 'runtime/alma-server'
    go = server / 'go/alma-server'
    for name, binary in [('UI', ui), ('Node', node), ('Go', go)]:
        run(['/usr/bin/lipo', binary, '-verify_arch', cpu], 'arch-' + name)
    run(['/usr/bin/codesign', '--verify', '--deep', '--strict', '--verbose=2', app], 'full-app-signature')
    legacy = app / 'Contents/Frameworks/Squirrel.framework'
    assert legacy.is_symlink() and os.readlink(legacy) == '../Resources/Squirrel.framework'
    shipit = legacy / 'Resources/ShipIt'
    assert shipit.is_file() and os.access(shipit, os.X_OK), 'legacy update relaunch entry missing'
    entitlements = run(['/usr/bin/codesign', '-d', '--entitlements', ':-', node], 'Node-entitlements')
    assert plistlib.loads(entitlements)['com.apple.security.cs.allow-jit'] is True
    resources = server / 'resources'
    for name in ['CalTool.app', 'SimTool.app', 'HapticTool.app', 'Alma Computer Use.app']:
        helper = resources / name
        meta = plistlib.loads((helper / 'Contents/Info.plist').read_bytes())
        binary = helper / 'Contents/MacOS' / meta['CFBundleExecutable']
        run(['/usr/bin/lipo', binary, '-verify_arch', cpu], 'helper-arch-' + name)
        run(['/usr/bin/codesign', '--verify', '--strict', helper], 'helper-signature-' + name)
    for name in ['alma-ocr', 'alma-input-monitor', 'alma-browser-tab']:
        binary = resources / 'activity-helpers' / name
        assert binary.with_name(name + '.swift').stat().st_size > 0
        run(['/usr/bin/lipo', binary, '-verify_arch', cpu], 'activity-arch-' + name)
        run(['/usr/bin/codesign', '--verify', '--strict', binary], 'activity-signature-' + name)
    assert (server / 'caltool/CalTool.app').resolve() == (resources / 'CalTool.app').resolve()
    assert (resources / 'web/index.html').is_file()
    assert list((resources / 'web').glob('*.wasm.gz'))
    for vendor in ['bun', 'uv', 'rtk', 'lark-cli']:
        assert (resources / vendor).is_dir(), vendor
    run([resources / 'CalTool.app/Contents/MacOS/CalTool', '--help'], 'calendar-helper-help')
    env = {k: v for k, v in os.environ.items() if not k.startswith(('ALMA_', 'ELECTRON_'))}
    env.update(DO_NOT_TRACK='1', DISABLE_TELEMETRY='1', DISABLE_ERROR_REPORTING='1',
               OTEL_SDK_DISABLED='true', CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC='1',
               HF_HUB_OFFLINE='1', TRANSFORMERS_OFFLINE='1')
    native_home = proof / 'native-home'
    native_home.mkdir(exist_ok=True)
    env.update(HOME=str(native_home), XDG_CONFIG_HOME=str(native_home / '.config'),
               XDG_DATA_HOME=str(native_home / '.local/share'))
    native_script = Path(__file__).resolve().with_name('macos-native-check.cjs')
    run([node, native_script, server], 'real-Node-native-modules-and-PTY', env=env, timeout=120)
    run(['/usr/bin/hdiutil', 'verify', images[0]], 'DMG-checksum')
    mount = proof / 'mount'
    mount.mkdir(exist_ok=True)
    attached = run(['/usr/bin/hdiutil', 'attach', '-readonly', '-nobrowse', '-plist',
                    '-mountpoint', mount, images[0]], 'DMG-mount')
    device = plistlib.loads(attached)['system-entities'][0]['dev-entry']
    try:
        assert sha256(mount / 'Alma.app/Contents/MacOS/Alma') == sha256(ui)
        run(['/usr/bin/codesign', '--verify', '--deep', '--strict', mount / 'Alma.app'], 'DMG-app-signature')
    finally:
        run(['/usr/bin/hdiutil', 'detach', device], 'DMG-unmount')
    reports = []
    for number in range(1, 4):
        sandbox = proof / ('selftest-' + str(number))
        sandbox.mkdir(exist_ok=True)
        home, tmp = sandbox / 'home', sandbox / 'tmp'
        home.mkdir(exist_ok=True)
        tmp.mkdir(exist_ok=True)
        report = sandbox / 'report.json'
        trial = dict(env, HOME=str(home), TMPDIR=str(tmp) + '/',
                     XDG_CONFIG_HOME=str(home / '.config'), XDG_DATA_HOME=str(home / '.local/share'),
                     ALMA_SELFTEST_DATA_DIR=str(sandbox), ALMA_SELFTEST_REPORT=str(report),
                     ALMA_NATIVE_PREFS=str(sandbox / 'prefs.json'), ALMA_GO_LAZY_NODE='0')
        # A Go health reply alone does not prove the Node child finished
        # booting. Round 2 must proxy this request to the real bundled Node.
        trial['ALMA_GO_ROUTES'] = '-health' if number == 2 else 'all'
        run([ui, '--self-test'], 'complete-bundle-start-' + str(number), env=trial, cwd=sandbox, timeout=110)
        data = json.loads(report.read_text())
        assert data['ok'] and data['server']['bundled'], data
        assert data['health']['status'] == 200, data
        if number == 2:
            assert 'goVersion' not in data['health']['body'], data
        else:
            assert data['health']['body']['goVersion'] == version, data
        assert data['health']['body']['version'] == version, data
        assert data['whisper']['loaded'] and len(data['serverWorkers']) == 7, data
        reports.append({'round': number, 'startupMs': data['startupMs'], 'port': data['port'],
                        'healthBackend': 'Node through Go proxy' if number == 2 else 'Go', 'ok': True})
        for _ in range(20):
            with socket.socket() as connection:
                if connection.connect_ex(('127.0.0.1', data['port'])) != 0:
                    break
            time.sleep(0.1)
        else:
            raise RuntimeError('self-test left its backend running')
    summary = {'ok': True, 'version': version, 'arch': arch, 'rounds': reports,
               'source': os.environ.get('GITHUB_SHA'), 'adHocSigned': True, 'notarized': False}
    (proof / 'summary.json').write_text(json.dumps(summary, indent=2))
    print(json.dumps(summary), flush=True)


try:
    main()
except Exception as error:
    (proof / 'failure.json').write_text(json.dumps({'ok': False, 'error': str(error)}, indent=2))
    raise
