import js from '@eslint/js'
import globals from 'globals'
import fsdImports from 'eslint-plugin-feature-sliced-design-imports'
import reactHooks from 'eslint-plugin-react-hooks'
import reactRefresh from 'eslint-plugin-react-refresh'
import tseslint from 'typescript-eslint'
import { defineConfig, globalIgnores } from 'eslint/config'

export default defineConfig([
  globalIgnores(['dist']),
  {
    files: ['**/*.{ts,tsx}'],
    extends: [
      js.configs.recommended,
      tseslint.configs.recommended,
      reactHooks.configs.flat.recommended,
      reactRefresh.configs.vite,
    ],
    languageOptions: {
      globals: globals.browser,
    },
    plugins: {
      'feature-sliced-design-imports': fsdImports,
    },
    settings: {
      'feature-sliced-design-imports/alias': '@',
      'feature-sliced-design-imports/ignoreFiles': [
        '**/*.config.*',
        '**/*.test.*',
        '**/*.spec.*',
      ],
    },
    rules: {
      'feature-sliced-design-imports/layer-imports': 'error',
      'feature-sliced-design-imports/public-api-imports': [
        'error',
        {
          testFilePatterns: ['**/*.test.*', '**/*.spec.*'],
        },
      ],
      'feature-sliced-design-imports/relative-imports': [
        'error',
        {
          ignoreFilesPattern: ['**/index.ts'],
        },
      ],
    },
  },
])
