// @ts-check

import { defineConfig } from 'eslint/config'
import tsEslint from 'typescript-eslint'

export default defineConfig([
  tsEslint.configs.recommended,
  {
    files: ['src/**/*.{ts,js}'],
  },
])