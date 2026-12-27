// Executed by the final app's bundled Node on a real Mac. No model downloads.
const assert = require('node:assert/strict');
const path = require('node:path');
const { createRequire } = require('node:module');
const req = createRequire(path.resolve(process.argv[2], 'lib/package.json'));
async function main() {
  const Database = req('better-sqlite3');
  const db = new Database(':memory:');
  assert.equal(db.prepare('select 7 as n').get().n, 7);
  db.loadExtension(req('sqlite-vec').getLoadablePath());
  assert.match(db.prepare('select vec_version() as v').get().v, /^v?\d/);
  db.close();
  req(`@napi-rs/canvas-darwin-${process.arch}`);
  const canvas = req('@napi-rs/canvas').createCanvas(8, 8);
  canvas.getContext('2d').fillRect(0, 0, 8, 8);
  assert.ok(canvas.toBuffer('image/png').length > 20);
  const sharp = req('sharp');
  req(`@img/sharp-darwin-${process.arch}/sharp.node`);
  const image = await sharp({create: {width: 8, height: 8, channels: 4, background: '#123456'}}).png().toBuffer();
  assert.equal((await sharp(image).metadata()).width, 8);
  assert.ok(Array.isArray(req('onnxruntime-node').listSupportedBackends()));
  // createRequire selects this package's CommonJS export from the bundle.
  const transformers = req('@huggingface/transformers');
  assert.equal(typeof transformers.pipeline, 'function');
  // These two entrypoints silently fall back to JavaScript on load error.
  // Ask the binding loader directly so a missing/bad native addon fails CI.
  const loadBinding = req('node-gyp-build');
  const bufferutil = loadBinding(path.dirname(req.resolve('bufferutil/package.json')));
  const validateUTF8 = loadBinding(path.dirname(req.resolve('utf-8-validate/package.json')));
  assert.equal(typeof bufferutil.mask, 'function');
  assert.equal(validateUTF8(Buffer.from('alma')), true);
  await req('@fugood/whisper.node').loadWhisperModule();
  await new Promise((resolve, reject) => {
    const p = req('node-pty').spawn('/bin/sh', ['-c', 'printf alma-native-pty; exit 7'], {});
    let output = '';
    const timer = setTimeout(() => { p.kill(); reject(new Error('PTY timed out')); }, 10000);
    p.onData(data => output += data);
    p.onExit(({exitCode}) => {
      clearTimeout(timer);
      try { assert.equal(exitCode, 7); assert.match(output, /alma-native-pty/); resolve(); }
      catch (error) { reject(error); }
    });
  });
  console.log(JSON.stringify({ok: true, node: process.version, abi: process.versions.modules,
    arch: process.arch, checks: ['sqlite', 'sqlite-vec', 'canvas', 'sharp', 'onnx', 'transformers',
      'bufferutil', 'utf-8-validate', 'whisper', 'real-pty']}));
}
const deadline = setTimeout(() => { console.error('native checks timed out'); process.exit(1); }, 90000);
main().then(() => { clearTimeout(deadline); }, error => { console.error(error); process.exit(1); });
