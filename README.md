# Seigo - 書籍正誤・参考情報管理システム

書籍の版/刷ごとに正誤（erratum）と参考情報（reference）を管理するWebアプリケーションです。

開発者・AI エージェント向けの構成・制約の早見は **[AGENTS.md](AGENTS.md)** を参照してください。

## 機能概要

- 書籍と版/刷の管理
- ページごとの正誤情報・参考情報の登録
  - 正誤情報：位置・訂正内容・備考の3フィールド構成
  - 参考情報：マークダウン対応の自由記述
- 正誤の修正状況追跡（未修整/修正済み）
- ページ横断検索（ローマ数字対応）
- Slack通知機能（書籍ごとに設定可能）
- リアクション機能（👍、👎、レビュー中など）
- 書影（表紙画像）アップロード
- レスポンシブデザイン

## 必要な環境

- Go 1.17以降
- GCC（go-sqlite3のビルドに必要）

## ローカルでの起動手順

### 1. リポジトリのクローン

```bash
git clone <repository-url>
cd seigo
```

### 2. 依存関係のインストール

```bash
go mod download
```

### 3. GitHub OAuth Appの設定

認証機能を使うには、GitHub OAuth Appが必要です。

#### 3-1. GitHub OAuth Appを作成

1. https://github.com/settings/developers にアクセス
2. 「OAuth Apps」→「New OAuth App」をクリック
3. 以下を入力：
   - **Application name**: `Seigo Dev` (任意)
   - **Homepage URL**: `http://127.0.0.1:8080`
   - **Authorization callback URL**: `http://127.0.0.1:8080/auth/callback`
4. 「Register application」をクリック
5. **Client ID** をコピー
6. 「Generate a new client secret」をクリックして **Client Secret** をコピー

#### 3-2. 環境変数の設定

```bash
# .env.example を .env にコピー
cp .env.example .env

# .env を編集して以下を設定
# GITHUB_CLIENT_ID=<上でコピーしたClient ID>
# GITHUB_CLIENT_SECRET=<上でコピーしたClient Secret>
# SESSION_HMAC_KEY=<openssl rand -hex 32 で生成>

# または自動設定スクリプトを使用
source setup-env.sh
```

### 4. ビルド

```bash
go build -o seigo ./cmd/app
```

### 5. 起動

**方法1: 起動スクリプトを使用（推奨）**

```bash
./start.sh
```

**方法2: 直接起動**

```bash
# 環境変数を読み込む
source setup-env.sh

# 起動
./seigo -db ./seigo.db -listen 127.0.0.1:8080
```

オプション:
- `-db`: SQLiteデータベースファイルのパス（デフォルト: `./seigo.db`）
- `-listen`: リッスンアドレス（デフォルト: `127.0.0.1:8080`）

### 6. アクセス

ブラウザで以下のURLにアクセス:

```
http://127.0.0.1:8080/
```

### 7. 初回セットアップ

#### 本番データベースの場合

1. 「ログイン」をクリックしてGitHubで認証
2. 「管理画面」→「新しい書籍を登録」
3. 書籍を作成すると、自動的にあなたが管理者になります
4. 書籍管理画面で他のユーザーを管理者として追加できます

#### テストデータベースの場合（開発用）

サンプルデータが入ったテストデータベースを作成できます：

```bash
# テストデータベースを作成
./scripts/setup-test-db.sh

# サンプルデータを投入
go run scripts/load-sample-data.go -db ./test.db

# テストデータベースで起動
./seigo -db ./test.db
```

テストユーザー（GitHub ID: 12345678, Username: testuser）が自動的に作成されます。

## 使い方

### 1. 書籍の登録

1. トップページで「新しい書籍を登録」フォームに入力
2. 書籍ID（slug形式、例: `go-programming`）とタイトルを入力
3. 「登録」ボタンをクリック

### 2. 版/刷の登録

1. 書籍詳細ページで「新しい版/刷を登録」フォームに入力
2. 版ID（例: `1st-1print`）、版ラベル（例: `第1版第1刷`）、順序（数値）を入力
3. 「登録」ボタンをクリック

### 3. ページの正誤・参考情報の登録

1. 書籍詳細ページの「ページ検索」で版/刷とページ番号を入力
2. ページ詳細画面で「新しい情報を投稿」フォームに入力
3. 種類（正誤/参考情報）を選択
4. 内容を入力
5. 正誤の場合、修正状況（未修整/修正済み）を選択
6. 「投稿」ボタンをクリック

## プロジェクト構成

```
seigo/
├── cmd/
│   └── app/
│       └── main.go              # アプリケーションエントリーポイント
├── internal/
│   ├── db/
│   │   ├── db.go                # データベース接続とマイグレーション
│   │   ├── repository.go        # データアクセス層
│   │   └── migrations/          # SQLマイグレーションファイル
│   ├── http/
│   │   └── handlers/
│   │       └── handlers.go      # HTTPハンドラー
│   ├── model/
│   │   └── model.go             # データモデル定義
│   ├── page/
│   │   ├── normalize.go         # ページラベル正規化
│   │   └── normalize_test.go    # テスト
│   └── templates/               # HTMLテンプレート
│       ├── home.html
│       ├── book.html
│       └── page.html
├── db/
│   └── migrations/              # マイグレーションファイル（オリジナル）
├── static/
│   └── css/
│       └── style.css            # スタイルシート
├── go.mod
├── go.sum
└── README.md
```

## テスト

```bash
# ページ正規化のテスト
go test ./internal/page/

# 全テスト
go test ./...
```

## データベーススキーマ

- `books`: 書籍情報（タイトル、著者、ISBN、書影、Slack Webhook URLなど）
- `editions`: 版/刷情報（版ID、ラベル、順序、ページ数ヒント）
- `pages`: ページ情報（ページ番号、ソート順）
- `items`: 正誤・参考情報
  - 正誤（erratum）: `location`, `correction`, `note`フィールド
  - 参考（reference）: `body`フィールド
- `posts`: コメント
- `links`: 外部リンク
- `users`: ユーザー情報（GitHubアカウント）
- `book_admins`: 書籍ごとの管理者
- `system_admins`: システム管理者
- `reactions`: アイテムやコメントへのリアクション

詳細は `db/migrations/` ディレクトリのマイグレーションファイルを参照してください。

## ページラベルの正規化

ページ番号は以下のルールで正規化され、版間の横断検索が可能です:

- 前後の空白を除去、連続空白を1つに縮約
- ASCII英字を小文字化
- ローマ数字（i, ii, iii, ...）も小文字化
- 算用数字のみの場合、先頭ゼロを除去（`0012` → `12`）

例:
- `I` と `i` は同じページとして扱われる
- `XII` と `xii` は同じページとして扱われる
- `0012` と `12` は同じページとして扱われる

## 実装済み機能

以下の機能がすべて実装されています:

- [x] GitHub OAuth認証（ログイン/ログアウト）
- [x] セッション管理とCSRF対策
- [x] 書籍ごとの管理者権限管理 + システム管理者機能
- [x] 基本的なCRUD機能（書籍/版/刷/ページ/正誤情報/参考情報）
- [x] 正誤情報の3フィールド構造（位置・訂正内容・備考）
- [x] ページ横断検索（全版表示）
- [x] 正誤一覧ページ（版別/書籍全体、参考情報も含む）
- [x] コメント機能（posts）
- [x] リアクション機能（👍👎など）
- [x] 外部リンク機能（links）
- [x] 書影（表紙画像）アップロード
- [x] Slack Webhook通知（書籍ごとに設定可能）
- [x] エクスポート機能（JSON/CSV/Markdown形式）
- [x] レスポンシブデザイン
- [x] GitHubイシューからのインポート機能

## 環境変数

本番環境では以下の環境変数を設定してください:

```bash
export GITHUB_CLIENT_ID="your_github_oauth_app_client_id"
export GITHUB_CLIENT_SECRET="your_github_oauth_app_client_secret"
export GITHUB_REDIRECT_URL="https://your-domain.com/auth/callback"
export SESSION_HMAC_KEY="random-secure-key-for-session-signing"
```

開発環境では、これらが未設定の場合はデフォルト値が使用されます（警告が表示されます）。

## API エンドポイント

### 公開エンドポイント
- `GET /` - サービスホーム
- `GET /b/{book_id}` - 書籍トップページ
- `GET /b/{book_id}/e/{edition_id}/p/{page_label}` - ページ詳細
- `GET /b/{book_id}/p/{page_label}` - ページ横断検索
- `GET /b/{book_id}/e/{edition_id}/errata` - 版別正誤一覧
- `GET /b/{book_id}/errata` - 書籍全体の正誤一覧
- `GET /export/{book_id}/errata.json` - JSON形式エクスポート
- `GET /export/{book_id}/errata.csv` - CSV形式エクスポート
- `GET /export/{book_id}/errata.md` - Markdown形式エクスポート

### 認証が必要なエンドポイント
- `GET /auth/login` - GitHub OAuth ログイン開始
- `GET /auth/callback` - GitHub OAuth コールバック
- `GET /auth/logout` - ログアウト
- `POST /items` - 正誤情報の投稿
- `GET /admin` - 全体管理画面
- `POST /admin/books` - 書籍作成

### 書籍管理者のみ
- `GET /b/{book_id}/admin` - 書籍管理画面
- `POST /editions` - 版/刷の作成
- `POST /items/update-status` - 正誤ステータスの更新
- `POST /admin/book-admins/add` - 管理者追加
- `POST /admin/book-admins/remove` - 管理者削除

## 本番環境へのデプロイ

### Fly.io（推奨・無料）

**コストをかけずに運用**できるFly.ioへのデプロイ方法は [DEPLOY.md](DEPLOY.md) を参照してください。

**特徴：**
- 月額 $0 で運用可能（無料枠内）
- SQLiteがそのまま使える
- 自動SSL証明書
- 簡単デプロイ（`flyctl deploy`のみ）
- 東京リージョンあり

**クイックスタート：**
```bash
# 1. Fly.io CLI インストール
curl -L https://fly.io/install.sh | sh

# 2. ログイン
flyctl auth login

# 3. デプロイ設定
flyctl launch --no-deploy

# 4. 環境変数設定
flyctl secrets set GITHUB_CLIENT_ID="..." GITHUB_CLIENT_SECRET="..." SESSION_HMAC_KEY="..."

# 5. 永続ボリューム作成
flyctl volumes create seigo_data --region nrt --size 1

# 6. デプロイ
flyctl deploy
```

詳細は [DEPLOY.md](DEPLOY.md) を参照してください。

## ライセンス

未定

## 開発者向け情報

開発環境のセットアップ、プロジェクト構造、テストなど詳細は [DEVELOPERS.md](DEVELOPERS.md) を参照してください。
