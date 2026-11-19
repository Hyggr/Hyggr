// Lints the Tailwind classes against the design system in src/app.css.
// Only Tailwind rules for now; Prettier handles formatting.
import betterTailwindcss from 'eslint-plugin-better-tailwindcss';
import svelte from 'eslint-plugin-svelte';
import ts from 'typescript-eslint';

// The raw palette (fjord-500, ink-300, ...). Components use the semantic tokens.
const PALETTE = 'frost|amber|fjord|pine|ink|berry';

/** @type {import('eslint').Linter.Config[]} */
export default [
	{ ignores: ['dist/', 'node_modules/', 'static/'] },
	// Parse .svelte files, with TypeScript in <script lang="ts">.
	...svelte.configs['flat/base'],
	{
		files: ['**/*.svelte', '**/*.svelte.ts'],
		languageOptions: { parserOptions: { parser: ts.parser, extraFileExtensions: ['.svelte'] } }
	},
	{ files: ['**/*.ts'], languageOptions: { parser: ts.parser } },
	{
		files: ['src/**/*.{svelte,ts}'],
		plugins: { 'better-tailwindcss': betterTailwindcss },
		settings: {
			'better-tailwindcss': {
				entryPoint: 'src/app.css',
				// Besides class attributes, also check strings in variables such as
				// `sizeClass` or `variantClass` (and the objects they hold).
				selectors: [
					{ kind: 'attribute', name: '^class(:.*)?$', match: [{ type: 'strings' }] },
					{
						kind: 'variable',
						name: '^\\w*[cC]lass(es|Name)?$',
						match: [{ type: 'strings' }, { type: 'objectValues' }]
					}
				]
			}
		},
		rules: {
			// Classes that don't exist: Tailwind's removed defaults (text-2xl,
			// rounded-xl, bg-red-500, ...) and typos.
			'better-tailwindcss/no-unknown-classes': [
				'error',
				// Classes defined in a component's own <style> block.
				{ ignore: ['^fill$', '^wheel$'] }
			],
			'better-tailwindcss/no-conflicting-classes': 'error',
			'better-tailwindcss/no-duplicate-classes': 'error',
			'better-tailwindcss/no-restricted-classes': [
				'error',
				{
					restrict: [
						{
							pattern: `^(.*:)?[\\w-]+-(${PALETTE})-\\d+(\\/\\d+)?$`,
							message:
								'"$0" uses the raw palette. Use a semantic color from src/app.css such as bg-surface or text-secondary.'
						},
						{
							pattern:
								'^(.*:)?(bg|text|border|outline|ring|fill|stroke|from|to|via|shadow|decoration|accent|caret)-\\[(#|rgb|hsl|oklch|color).*\\]$',
							message: '"$0" is a one-off color. Use a semantic color from src/app.css.'
						},
						{
							pattern: '^(.*:)?rounded(-\\w+)?-\\[.*\\]$',
							message: '"$0" is a one-off radius. Use rounded-md, rounded-sm or rounded-full.'
						},
						{
							pattern: '^(.*:)?(text|leading|tracking|font)-\\[.*\\]$',
							message:
								'"$0" is a one-off type value. Use a text style such as text-body, text-label or text-h2.'
						}
					]
				}
			]
		}
	},
	// The design board shows the raw palette on purpose.
	{
		files: ['src/design/**'],
		rules: { 'better-tailwindcss/no-restricted-classes': 'off' }
	}
];
