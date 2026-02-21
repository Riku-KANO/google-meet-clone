---
name: Svelte 5 & Storybook UI Component Development
description: Svelte 5によるUIコンポーネント開発およびStorybook (.stories.svelte) を用いたカタログ化の標準的な手順
---

# Svelte 5 & Storybook UI Component Development

このプロジェクトでは Svelte 5 の最新機能（Runes: `$props()`, `$state()`, `$derived()` など）を活用して、UIコンポーネントおよびページを実装します。また、実装したコンポーネントはアクセシビリティ（A11y）を意識して構築し、Storybook上で視覚的にテスト可能なカタログとして管理します。

## 1. コンポーネントの実装規則 (Svelte 5 Runes)

- 状態管理には `let` 宣言と `$state()` 、派生状態には `$derived()`、副作用には `$effect()` を用います。
- 従来の `export let propertyName;` は使用せず、コンポーネントのPropsはTypeScriptの `interface Props {}` として定義し、`$props()` で受け取ります。
- 従来の `createEventDispatcher` は非推奨です。イベントの発火はコールバック関数（例: `onClick?: () => void`）を `Props` に定義して親から注入する形を使用してください。
- Snippet (`{@render children()}`) を用いて、スロットの代わりに子要素を描画します。

**例 (Button.svelte):**
```svelte
<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		variant?: 'primary' | 'secondary' | 'ghost';
		disabled?: boolean;
		onClick?: () => void;
		children?: Snippet;
	}

	let { variant = 'primary', disabled = false, onClick, children }: Props = $props();
</script>

<button {disabled} onclick={onClick}>
	{@render children?.()}
</button>
```

## 2. アクセシビリティ (A11y) の担保

UIコンポーネントを設計する際は、キーボード操作やスクリーンリーダーを考慮した実装を心掛けます。
- **`Modal.svelte` / ダイアログ:** 背景（Backdrop）のキーボードイベントは `tabindex` や `role="button"` で不自然に受けるのではなく、`<svelte:window onkeydown={...}>` を用いてグローバルでEscapeキーを監視します。また、背景要素には `role="presentation"` を付与します。
- **`Input.svelte` / フォーム要素:** `label` の `for` と `input` の `id` が必ず紐づくようにします。親から `id` が渡されない場合は、コンポーネント側でランダムな一意のID（`Math.random().toString(...)` など）をフォールバックとして自動付与します。

## 3. Storybook (.stories.svelte) の書き方

CSF 3 (Component Story Format 3) を拡張した `@storybook/addon-svelte-csf` を利用して、`.stories.svelte` ファイルにストーリーを記述します。

- コンポーネントの挙動をモックするために `storybook/test` の `fn()` を利用してコールバックを監視します。
- Meta定義には `<script module>` を利用し、`defineMeta` を呼び出します。

**例 (Button.stories.svelte):**
```svelte
<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import Button from '../../lib/components/Button.svelte';
	import { fn } from 'storybook/test';

	const { Story } = defineMeta({
		title: 'Components/Button',
		component: Button,
		tags: ['autodocs'],
		args: {
			onClick: fn()
		}
	});
</script>

<Story name="Primary" args={{ variant: 'primary' }}>
	Primary Button
</Story>

<Story name="Disabled" args={{ disabled: true }}>
	Disabled Button
</Story>
```

ページコンポーネント（`+page.svelte`）用のStoryを作成する際は、必要に応じて SvelteKit 環境で使用されるMockデータ（`PageData` など）を `args` として渡し、実際の表示と状態変位をシミュレートしてください。
