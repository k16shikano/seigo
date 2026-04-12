# エージェント向けプロジェクトガイド（Seigo）

このファイルは、AI エージェントや新規参加者が **短時間でコードベースを把握し、修正・機能追加に着手する** ための入口です。詳細は `README.md`・`DEVELOPERS.md`・`spec.md`・`DEPLOY.md` を参照してください。

## 何のプロジェクトか

- **書籍の正誤（erratum）・参考情報（reference）・ページ単位のコメント（post）** を、版・刷（edition）ごとに管理する **Go + SQLite + html/template** の Web アプリ。
- 認証は **GitHub OAuth**。書籍管理者・システム管理者の権限モデルあり。

## まず読むファイル（優先順）

| 順 | パス | 内容 |
|----|------|------|
| 1 | `cmd/app/main.go` | ルート登録、ミドルウェアの巻き方、テンプレート読み込み、環境変数 |
| 2 | `internal/http/handlers/handlers.go` | 書籍トップ・ページ詳細・POST `/items` `/posts` など中核ハンドラ |
| 3 | `internal/http/handlers/errata.go` | 正誤一覧（書籍単位・版単位） |
| 4 | `internal/db/repository.go` | DB アクセスの実体（検索は `grep "^func (db \*DB)"` が早い） |
| 5 | `internal/page/normalize.go` / `validate.go` | ページラベル（ローマ数字等）の正規化・検証 |

## ディレクトリの役割

- `cmd/app/` … メインサーバ（**ここがエントリ**）
- `internal/http/handlers/` … HTTP ハンドラ（ビジネスフローはここが厚め）
- `internal/http/middleware/` … 認証・CSRF
- `internal/auth/` … OAuth・セッション（署名クッキー）・**CSRF（HMAC 署名・ステートレス）**
- `internal/db/` … SQLite、`db/migrations` を起動時に適用
- `internal/model/` … ドメインモデル
- `internal/templates/` … `*.html`（`csrf_token` 用に `Request` を渡す）
- `internal/validation/` … 文字列長・Markdown サニタイズ（**Go の `regexp` は RE2。先読み `(?!…)` 不可**）
- `internal/notification/` … Slack Webhook
- `db/migrations/` … スキーマ変更は番号付き SQL を追加
- `Dockerfile` … 本番イメージ（`internal/templates` と `static` をコピー）

## ルーティング早見（`/b/`）

`main.go` 内の `/b/` ディスパッチ（`parts := strings.Split(...)`）が要所。

- `/b/{book_id}` … `BookErrata`（正誤一覧・版セレクタ）
- `/b/{book_id}/e/{edition_id}/p/{page_label}` … `PageDetail`（ページ＋投稿フォーム）
- `/b/{book_id}/e/{edition_id}/errata` … `EditionErrata`
- `/b/{book_id}/p/{page_label}` … `CrossEditionPage`
- `/b/{book_id}/admin` … 書籍管理（管理者）

フォーム POST の例: `/posts`（コメント）、`/items`・`/items/update`（正誤・参考、管理者）、`/reactions/*`（要ログイン）。

## データベースで必ず守ること（過去の不具合源）

マイグレーション **007** 以降、`editions` の実体は **`(book_id, id)` の複合キー**。

- **`edition_id` だけで `book_id` を引かない**（`SELECT book_id FROM editions WHERE id = ?` は別書籍と衝突し得る）。
- `UpsertPage`・`CreateItem`・`CreatePost`・`GetOrCreatePageItem` 等は **`book_id` を明示**して渡す。
- フォームには **`book_id` の hidden** が必要（`page.html` 等を踏襲）。

主要テーブル: `books`, `editions`, `pages`, `items`, `posts`, `users`, `book_admins`, `reactions`。

## 認証・CSRF・ミドルウェア順

外側から: `csrfMiddleware.WithCSRFToken` → `authMiddleware.WithUser` → `mux`。

- GET 時にコンテキストへ CSRF トークンを載せ、`csrf_token` テンプレート関数で埋め込む。
- CSRF は **`SESSION_HMAC_KEY` と同系のキーで HMAC 署名**（サーバメモリにトークン一覧を持たない）。**複数マシン・再送信に強い**。
- POST は `RequireCSRF` で検証。

## テンプレートの落とし穴

- `{{range .Posts}}` など **ループ内の `.` は要素型**（例: `PagePost`）。**`Request` はルートにしかない** → `{{csrf_token $.Request}}` を使う。
- 新規フォームで POST するなら **CSRF + 必須 hidden（`book_id` 等）** を既存画面に合わせる。

## 正規表現（`internal/validation` など）

Go の `regexp` は **RE2**。Perl の **否定先読み `(?!…)` はコンパイルエラー／panic の原因**になる。サニタイズは **分割・`ReplaceAllStringFunc`** 等で表現する。

## 本番・デプロイ

- **Fly.io** 想定。デプロイ: `flyctl deploy --remote-only`（`DEVELOPERS.md` / `DEPLOY.md`）。
- リポジトリの `.gitignore` に **`fly.toml` が含まれる場合**、ローカルにのみ存在する。設定は Fly ダッシュボードまたはローカルファイルを参照。
- DB はボリューム上の SQLite（例: `/data/seigo.db`）。**マイグレーションはアプリ起動時**。

## 機能追加・バグ修正の典型的な入り口

| やりたいこと | 主に触る場所 |
|--------------|----------------|
| 新しいページ・フォーム | `internal/templates/*.html` + `handlers` + 必要なら `main.go` のルート |
| API・POST 処理 | `internal/http/handlers/*.go` |
| SQL・トランザクション | `internal/db/repository.go` + `db/migrations/` |
| ページ番号の扱い | `internal/page/` |
| ログイン・セッション | `internal/auth/session.go`, `handlers/auth.go` |
| CSRF 変更 | `internal/auth/csrf.go`, `middleware/csrf.go`, `cmd/app/main.go` |
| Slack | `internal/notification/slack.go`、ハンドラ内の `go func()`（panic でプロセス落ちうるので **recover** パターンあり） |

## ビルド・テスト

```bash
go build -o seigo ./cmd/app
go test ./...
```

CGO（`go-sqlite3`）のため、環境によっては GCC が必要。

## 用語

- **erratum** … 正誤（location / correction / note）
- **reference** … 参考情報（body）
- **post** … ユーザー向けコメント（ページに紐づく）

---

更新方針: **アーキテクチャや「必ず守る制約」が変わったら、このファイルを一緒に更新する**と、次回以降のエージェントの精度が保たれます。
