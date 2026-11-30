// ESLint 8 配置：TypeScript + React（React 17 自动导入）
// 由 AI 开发流程初始化，按项目实际代码和 ESLint 约定调整。
const { existsSync } = require('node:fs');
const { join } = require('node:path');
const autoImportFile = join(__dirname, '.eslintrc-auto-import.json');
const autoImportGlobals = existsSync(autoImportFile) ? require(autoImportFile) : { globals: {} };

module.exports = {
  root: true,
  env: {
    browser: true,
    es2021: true,
    node: true,
  },
  extends: [
    'eslint:recommended',
    'plugin:@typescript-eslint/recommended',
    'plugin:react/recommended',
    'plugin:react-hooks/recommended',
    'prettier',
  ],
  parser: '@typescript-eslint/parser',
  parserOptions: {
    ecmaVersion: 'latest',
    sourceType: 'module',
    ecmaFeatures: { jsx: true },
  },
  plugins: ['@typescript-eslint', 'react', 'react-hooks'],
  settings: {
    react: { version: 'detect' },
  },
  // 自动导入的 React/Router 符号（unplugin-auto-import 生成的 globals）
  globals: autoImportGlobals.globals,
  ignorePatterns: [
    'dist',
    'node_modules',
    'webpack*.js',
    'scripts',
    '.eslintrc-auto-import.json',
  ],
  rules: {
    // 类型由 TypeScript 负责，关闭 react/prop-types
    'react/prop-types': 'off',
    // React 17 新 JSX 转换 + 自动导入，无需 React 在作用域
    'react/react-in-jsx-scope': 'off',
    // 交由 @typescript-eslint 接管
    'no-unused-vars': 'off',
    '@typescript-eslint/no-unused-vars': ['warn', { argsIgnorePattern: '^_', varsIgnorePattern: '^_' }],
    // 迁移代码存量较多，先放开，新代码建议显式类型
    '@typescript-eslint/no-explicit-any': 'off',
    '@typescript-eslint/explicit-module-boundary-types': 'off',
  },
};
