import { build } from 'esbuild';
import { mkdir, writeFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('.', import.meta.url));
const { outputFiles } = await build({ absWorkingDir: root, entryPoints: ['editor.mjs'], bundle: true, minify: true, legalComments: 'inline',
  platform: 'browser', format: 'iife', outfile: 'dist/engine.js', write: false, define: { 'process.env.NODE_ENV': '"production"' }, loader: { '.woff2': 'dataurl', '.ttf': 'dataurl' } });
const js = outputFiles.find(file => file.path.endsWith('.js')).text.replace(/<\/script/gi, '<\\/script');
const css = outputFiles.find(file => file.path.endsWith('.css')).text;
await mkdir(root + 'dist', { recursive: true });
await writeFile(root + 'dist/editor.htm', `<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; worker-src blob:"><title>在线工作簿</title><style>${css}\nhtml,body,#grid{margin:0;height:100%;width:100%}</style><body><div id="grid"></div><script>${js}</script></body></html>`);
