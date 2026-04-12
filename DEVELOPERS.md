# 開発者ガイド

書籍正誤管理システム（Seigo）の開発ガイドです。

AI エージェントやリポジトリの俯瞰用の短いガイドは **[AGENTS.md](AGENTS.md)** にあります。

## 目次

- [開発環境のセットアップ](#開発環境のセットアップ)
- [プロジェクト構造](#プロジェクト構造)
- [データベース](#データベース)
- [主要な機能](#主要な機能)
- [テスト環境](#テスト環境)
- [デプロイ](#デプロイ)

## 開発環境のセットアップ

### 必要なツール

- Go 1.21以上
- Git

### 環境変数

ローカル開発用に`.env`ファイルを作成してください：

```bash
# GitHub OAuth アプリケーション設定
GITHUB_CLIENT_ID=your_client_id_here
GITHUB_CLIENT_SECRET=your_client_secret_here
GITHUB_REDIRECT_URL=http://127.0.0.1:8080/auth/callback

# セッション管理用のHMACキー（32文字以上のランダムな文字列）
SESSION_HMAC_KEY=your_random_secret_key_here
```

GitHub OAuthアプリケーションの設定方法は[README.md](README.md)を参照してください。

### ローカルでの起動

```bash
# 依存関係のインストール
go mod download

# アプリケーションのビルドと起動
go build -o seigo ./cmd/app
./seigo
```

デフォルトでは`http://127.0.0.1:8080`でアクセスできます。

## プロジェクト構造

```
seigo/
├── cmd/
│   ├── app/                    # メインアプリケーション
│   ├── github-export/          # GitHubイシューからのインポートツール
│   ├── migrate-erratum-multifield/  # データ移行ツール
│   └── migrate-page-sort/      # ページソート移行ツール
├── db/
│   └── migrations/             # データベースマイグレーション
├── internal/
│   ├── auth/                   # 認証・セッション管理
│   ├── db/                     # データベースアクセス層
│   ├── http/
│   │   ├── handlers/           # HTTPハンドラ
│   │   └── middleware/         # HTTPミドルウェア
│   ├── model/                  # データモデル
│   ├── notification/           # Slack通知
│   ├── page/                   # ページ番号の正規化・検証
│   └── templates/              # HTMLテンプレート
├── scripts/                    # 開発用スクリプト
└── static/                     # 静的ファイル（CSS, images）
```

## データベース

### スキーマ

このアプリケーションはSQLiteを使用しています。マイグレーションは起動時に自動的に実行されます。

主要なテーブル：

- `books` - 書籍情報
- `editions` - 版・刷情報
- `pages` - ページ情報
- `items` - 正誤情報・参考情報
- `posts` - コメント
- `users` - ユーザー（GitHub）
- `book_admins` - 書籍管理者
- `reactions` - リアクション

### テストデータベースの作成

```bash
# テストデータベースを作成（マイグレーション適用済み）
./scripts/setup-test-db.sh

# サンプルデータを投入
go run scripts/load-sample-data.go -db ./test.db

# テストデータベースでアプリケーションを起動
./seigo -db ./test.db
```

### マイグレーション

マイグレーションは`db/migrations/`ディレクトリに配置されています。ファイル名は`001_description.sql`形式で番号順に実行されます。

新しいマイグレーションを追加する場合：

1. `db/migrations/`に新しい`.sql`ファイルを作成
2. ファイル名を次の番号で開始（例：`010_add_new_feature.sql`）
3. アプリケーション起動時に自動的に実行されます

## 主要な機能

### 1. 正誤情報の管理

正誤情報（erratum）は以下の3つのフィールドで構成されます：

- `location` - 問題箇所の位置（必須）
- `correction` - 訂正内容（任意）
- `note` - 備考（任意）

参考情報（reference）は`body`フィールドのみを使用します。

### 2. 版・刷の管理

各書籍は複数の版・刷（editions）を持つことができます。版・刷IDは書籍ごとにスコープされます（例：book1の"1st-1"とbook2の"1st-1"は別物）。

### 3. Slack通知

書籍管理画面でSlack Webhook URLを設定すると、以下のイベントで通知が送信されます：

- 新しい正誤情報の投稿
- 新しい参考情報の投稿
- 新しいコメントの投稿

通知の実装は`internal/notification/slack.go`を参照してください。

### 4. GitHub OAuth認証

ユーザー認証にはGitHub OAuthを使用しています。ユーザーは`read:user`スコープで認証されます。

## テスト環境

### ローカルテスト

```bash
# テストデータベースでアプリケーションを起動
./scripts/setup-test-db.sh
go run scripts/load-sample-data.go -db ./test.db
./seigo -db ./test.db
```

テストユーザー：
- GitHub ID: 12345678
- Username: testuser

### データ移行ツール

erratum itemsの旧形式から新形式への移行：

```bash
# ビルド
go build -o migrate-erratum-multifield ./cmd/migrate-erratum-multifield

# 実行（ドライラン）
./migrate-erratum-multifield -db ./seigo.db -dry-run

# 実行（実際に移行）
./migrate-erratum-multifield -db ./seigo.db
```

## デプロイ

このアプリケーションはFly.ioにデプロイされています。

### 本番環境へのデプロイ

```bash
# Fly.ioへのデプロイ
flyctl deploy --remote-only
```

### 環境変数の設定

```bash
# Secretsの設定
flyctl secrets set GITHUB_CLIENT_ID=xxx
flyctl secrets set GITHUB_CLIENT_SECRET=xxx
flyctl secrets set GITHUB_REDIRECT_URL=https://seigo.lambdanote.com/auth/callback
flyctl secrets set SESSION_HMAC_KEY=xxx
```

### データベースの確認

```bash
# SSHでアクセス
flyctl ssh console -a seigo

# データベースの確認
sqlite3 /data/seigo.db ".schema"
```

詳細は[DEPLOY.md](DEPLOY.md)を参照してください。

## コーディング規約

- Go標準のフォーマット（`gofmt`）に従う
- エラーハンドリングを適切に行う
- 公開関数にはコメントを追加する
- セキュリティ上の懸念（SQLインジェクション、XSSなど）に注意する

## トラブルシューティング

### マイグレーションエラー

マイグレーションが失敗した場合：

1. `schema_migrations`テーブルを確認
2. 失敗したマイグレーションを手動で修正
3. 必要に応じてデータベースをバックアップから復元

### Slack通知が送信されない

1. Webhook URLが正しく設定されているか確認
2. ログでエラーメッセージを確認
3. Slackのwebhook設定が有効か確認

## 参考リンク

- [Fly.io Documentation](https://fly.io/docs/)
- [Go Documentation](https://go.dev/doc/)
- [SQLite Documentation](https://www.sqlite.org/docs.html)
- [GitHub OAuth Documentation](https://docs.github.com/en/developers/apps/building-oauth-apps)
