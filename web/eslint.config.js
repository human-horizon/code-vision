// @ts-check
import eslint from '@eslint/js'
import tseslint from 'typescript-eslint'
import solid from 'eslint-plugin-solid/configs/typescript'

export default tseslint.config(
    {
        ignores: ['dist', 'node_modules', 'playwright-report', 'test-results'],
    },
    eslint.configs.recommended,
    ...tseslint.configs.recommended,
    {
        files: ['src/**/*.{ts,tsx}', 'tests/unit/**/*.{ts,tsx}'],
        ...solid,
    },
)
