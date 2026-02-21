---
name: SvelteKit Frontend Development
description: MVPフロントエンド（SvelteKit）の開発・実装方針と標準的な手順
---

# SvelteKit Frontend Development Skill

フロントエンドの機能追加や画面実装を行う際は、この手順に従って開発を進めてください。Google Meeting クローン（MVP）におけるUI/UXの一貫性を保ち、効率的に実装することを目的としています。

## 1. 開発ディレクトリと環境
- フロントエンドの実装は `apps/web` または `clients/web` ディレクトリ配下（SvelteKitプロジェクト内）で行います。
- 実装を開始する前に、`.agent/workflows/run-frontend-dev.md` を用いてローカル開発サーバー（`npm run dev`）を立ち上げ、ブラウザで変更を確認しながら進めてください。

## 2. コンポーネント指向の開発
- 画面設計（`docs/010_設計/01_画面設計.md`）に基づき、UIを小さな部品（コンポーネント）に分割して実装します（例: `Button.svelte`, `VideoGrid.svelte`, `ParticipantList.svelte`）。
- コンポーネントは `src/lib/components/` 配下に配置し、再利用性を高めてください。
- ページコンポーネント（ルーティングに対応する画面）は `src/routes/` 配下に配置します。

## 3. スタイリング (Styling)
- スタイルは、各コンポーネントの `<style>` ブロック内にスコープ付き（Scoped CSS）で記述することを基本とします。
- Tailwind CSS などのユーティリティクラスライブラリが導入されている場合は、それらを積極的に活用して迅速にスタイリングを行ってください。
- デザインはモダンで直感的なUI（マイクロインタラクションや明確なホバー/アクティブ状態）を意識してください。

## 4. API通信と状態管理
- バックエンドAPIとの通信（fetchなど）は、必要に応じて SvelteKit の `+page.ts` や `+page.server.ts` の `load` 関数を活用するか、コンポーネントの `onMount` ライフサイクルで実行します。
- LiveKit の接続状態や参加者リストなどの「アプリ全体で共有すべき状態」は、Svelteの `store` (`writable`, `derived` など) を作成し、`src/lib/stores/` で一元管理してください。

## 5. LiveKit 連携
- LiveKit コンポーネント（`@livekit/components-svelte` や `@livekit/components-react` のラッパー等、プロジェクトの選定に応じる）を使用する際は、LiveKit公式のベストプラクティスに従い、メディアトラックの購読とパブリッシュを適切に管理してください。

## 6. エラーハンドリングとUX
- 通信エラー、デバイス（カメラ・マイク）へのアクセス拒否、期間外アクセスなどの異常系ステータスに対しては、ユーザーにとって分かりやすいエラー画面やトースト通知を実装してください。
