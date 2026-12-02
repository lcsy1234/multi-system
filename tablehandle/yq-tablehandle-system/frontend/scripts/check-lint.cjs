const { execFileSync } = require('node:child_process');
const path = require('node:path');
const { ESLint } = require('eslint');
const baseline = require('./lint-baseline.json');

const root = path.resolve(__dirname, '..');

function git(args) {
  return execFileSync('git', args, { cwd: root, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 });
}

async function lintStagedFiles(eslint) {
  const files = git(['diff', '--cached', '--name-only', '--diff-filter=ACMRT', '-z'])
    .split('\0')
    .filter((file) => /^(src|examples)\/.*\.(ts|tsx|js|jsx)$/.test(file));

  const results = [];
  for (const file of files) {
    const content = git(['show', `:${file}`]);
    results.push(...(await eslint.lintText(content, { filePath: file })));
  }
  return results;
}

function diagnosticsAboveBaseline(result) {
  const file = path.relative(root, result.filePath).split(path.sep).join('/');
  const remaining = { ...baseline[file] };
  return result.messages.filter(({ ruleId, severity }) => {
    const key = `${severity}:${ruleId}`;
    if (!remaining[key]) return true;
    remaining[key]--;
    return false;
  });
}

async function main() {
  const eslint = new ESLint({ cwd: root });
  const results = await lintStagedFiles(eslint);
  const regressions = results.flatMap((result) => {
    const messages = diagnosticsAboveBaseline(result);
    if (messages.length === 0) return [];
    const errorCount = messages.filter((message) => message.severity === 2).length;
    return [
      {
        ...result,
        messages,
        errorCount,
        warningCount: messages.length - errorCount,
        fixableErrorCount: 0,
        fixableWarningCount: 0,
      },
    ];
  });

  if (regressions.length > 0) {
    const formatter = await eslint.loadFormatter('stylish');
    console.error(formatter.format(regressions));
    console.error('Lint 诊断超出基线，请修复上面的错误或告警。');
    process.exitCode = 1;
    return;
  }

  console.log(`Lint 检查通过（${results.length} 个暂存文件，诊断未超出基线）`);
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
