# タイピングゲーム (Typing Game)

これは [`create-next-app`](https://nextjs.org/docs/app/api-reference/cli/create-next-app) を使用してブートストラップされた [Next.js](https://nextjs.org) プロジェクトです。

## Claude 使用状況

このプロジェクトでは [Claude Code Action](https://github.com/anthropics/claude-code-action) を使用して、GitHub Issues・Pull Requests の自動対応を行っています。

| 項目 | 内容 |
|------|------|
| 利用モデル | Claude Sonnet 4.6 |
| 主な用途 | Issue対応、コードレビュー、PR作成 |
| トリガー | `@claude` メンション |

### 使用量の変化履歴

| 日付 | Issue/PR | 内容 | 概算トークン数 |
|------|----------|------|--------------|
| 2026-06-16 | #7 | README更新（テスト） | 約 2,000 tokens |

> **備考**: 上記のトークン数は概算です。実際の使用量は [GitHub Actions のログ](https://github.com/Kumoichi/typing-game/actions) で確認できます。

## はじめに

まず、開発サーバーを起動してください：

```bash
npm run dev
# または
yarn dev
# または
pnpm dev
# または
bun dev
```

ブラウザで [http://localhost:3000](http://localhost:3000) を開いて結果を確認してください。

`app/page.tsx` を編集することでページの変更を開始できます。ファイルを編集すると、ページは自動的に更新されます。

このプロジェクトでは [`next/font`](https://nextjs.org/docs/app/building-your-application/optimizing/fonts) を使用して、Vercel 提供の新しいフォントファミリー [Geist](https://vercel.com/font) を自動的に最適化・読み込みます。

## 詳細を学ぶ

Next.js についてさらに詳しく知るには、以下のリソースをご参照ください：

- [Next.js ドキュメント](https://nextjs.org/docs) - Next.js の機能と API について学ぶ
- [Next.js を学ぶ](https://nextjs.org/learn) - インタラクティブな Next.js チュートリアル

[Next.js の GitHub リポジトリ](https://github.com/vercel/next.js) もご覧ください。フィードバックやコントリビューションを歓迎しています！

## Vercel へのデプロイ

Next.js アプリをデプロイする最も簡単な方法は、Next.js の開発元が提供する [Vercel プラットフォーム](https://vercel.com/new?utm_medium=default-template&filter=next.js&utm_source=create-next-app&utm_campaign=create-next-app-readme) を使用することです。

詳細については [Next.js デプロイメントドキュメント](https://nextjs.org/docs/app/building-your-application/deploying) をご確認ください。
