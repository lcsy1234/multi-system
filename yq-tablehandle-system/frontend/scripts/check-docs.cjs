const fs = require('node:fs');
const path = require('node:path');
const { parsers } = require('prettier/plugins/markdown');
const { scripts = {} } = require('../package.json');

const root = path.resolve(__dirname, '..');
const scriptNames = new Set(Object.keys(scripts));
const shellLanguages = new Set(['sh', 'bash', 'shell', 'zsh']);
const yarnCommands = new Set(
  (
    'access add audit autoclean bin cache check config create exec generate-lock-entry generateLockEntry global help ' +
    'import info init install licenses link list login logout node outdated owner pack policies publish remove run tag ' +
    'team unlink unplug upgrade upgrade-interactive upgradeInteractive version versions why workspace workspaces'
  ).split(' '),
);
function markdownFiles(directory) {
  if (!fs.existsSync(path.join(root, directory))) return [];
  return fs.readdirSync(path.join(root, directory), { withFileTypes: true }).flatMap((entry) => {
    const file = path.join(directory, entry.name);
    if (entry.isDirectory()) return markdownFiles(file);
    return entry.isFile() && file.endsWith('.md') ? [file] : [];
  });
}

function existsInRepo(target) {
  const relative = path.relative(root, target);
  if (relative === '..' || relative.startsWith(`..${path.sep}`) || !fs.existsSync(target)) return false;

  // macOS may resolve a path even when its spelling differs from the directory entry.
  let directory = root;
  for (const name of relative.split(path.sep).filter(Boolean)) {
    if (!fs.readdirSync(directory).includes(name)) return false;
    directory = path.join(directory, name);
  }
  return true;
}

function checkLink(value, parent, report) {
  const destination = value.split(/[?#]/, 1)[0];
  if (!destination || /^(?:[a-z][a-z0-9+.-]*:|\/\/)/i.test(destination)) return;

  let localPath;
  try {
    localPath = decodeURIComponent(destination);
  } catch {
    report(`链接无法解析 ${value}`);
    return;
  }
  const target = localPath.startsWith('/') ? path.resolve(root, `.${localPath}`) : path.resolve(parent, localPath);
  if (!existsInRepo(target)) report(`链接目标不存在 ${value}`);
}

function checkCommands(value, report) {
  const separators = /"(?:\\.|[^"\\])*"|'[^']*'|\\.|(?<![^\s;&|])#.*$|[;&|]+/g;
  const commands = value.replace(separators, (token) => {
    if (token.startsWith('#')) return '';
    return /^[;&|]/.test(token) ? '\n' : token;
  });

  for (const part of commands.split('\n')) {
    const command = part.trim().replace(/^(?:\$\s+)?(?:[A-Za-z_]\w*=(?:"[^"]*"|'[^']*'|\S+)\s+)*/, '');
    const invocation = /^(yarn\s+run|npm\s+run|yarn)\s+(["']?)([\w][\w:.-]*)\2(?=\s|$)/.exec(command);
    if (invocation) {
      const [, runner, , name] = invocation;
      if (runner === 'yarn' && yarnCommands.has(name)) continue;
      if (!scriptNames.has(name)) report(`package.json 中不存在脚本 ${name}`);
    }
    const localScript = /^(?:bash|sh|node)\s+(["']?)([^\s"']+)\1(?=\s|$)/.exec(command);
    if (localScript?.[2].startsWith('scripts/')) checkLink(localScript[2], root, report);
  }
}

function checkDocument(file) {
  const parent = path.dirname(path.join(root, file));
  const text = fs.readFileSync(path.join(root, file), 'utf8');
  const failures = [];
  const report = (line, message) => failures.push(`${file}:${line} ${message}`);

  function visit(node) {
    const line = node.position.start.line;
    const reportHere = (message) => report(line, message);
    if (node.type === 'link' || node.type === 'definition' || node.type === 'image') {
      checkLink(node.url, parent, reportHere);
    } else if (node.type === 'inlineCode') {
      checkCommands(node.value, reportHere);
    } else if (node.type === 'code' && shellLanguages.has(node.lang)) {
      node.value.split(/\r?\n/).forEach((command, index) => {
        checkCommands(command, (message) => report(line + index + 1, message));
      });
    }
    for (const child of node.children ?? []) visit(child);
  }

  visit(parsers.markdown.parse(text));
  return failures;
}

const entryFiles = ['AGENTS.md', 'README.md', 'GLOSSARY.md'];
const files = [
  ...entryFiles.filter((file) => fs.existsSync(path.join(root, file))),
  ...markdownFiles('docs/agents'),
  ...markdownFiles('docs/tasks'),
  ...markdownFiles('rules'),
  ...markdownFiles('examples'),
].sort();
const failures = files.flatMap(checkDocument);
if (failures.length) {
  console.error(failures.join('\n'));
  process.exitCode = 1;
} else {
  console.log(`文档引用检查通过（${files.length} 份）`);
}
