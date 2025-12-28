# 指示書：書籍正誤・参考情報管理アプリ（Go + SQLite + TypeScript / AWS）

## 0. 概要

### 目的

* 書籍ごとに「版/刷（Edition）」を登録し、各 Edition の「ページ参照（PageRef）」に対して「正誤（erratum）」および「参考情報（reference）」を蓄積・閲覧・エクスポートできるWebアプリを実装する。
* 情報の最小単位は常に `（Edition, PageRef）` に紐づく。
* 版間の対応付け（ページ移動追跡）は行わない。
* 外部表示は常に「このページの正誤と参考情報（PageItems）」として統一し、内部データ構造を外に出さない。
* 投稿時に必ず当該ページの既存PageItemsを先に表示し、重複を抑止する。
* 自前のアカウント管理を持たない。閲覧は匿名、書き込みのみGitHub OAuth。
* 実装は Go と SQLite。フロントは TypeScript を使用してよい（SPAは不要、必要最小限のJS）。

### 非目標

* PDF本文・原稿との機械的対応付け（アンカー挿入、OCR、ページ指紋、アラインメント等）は行わない。
* 自前ユーザー登録、メール通知、複雑なワークフロー管理。

---

## 1. 用語と外部表示（外形仕様）

### 外部表示の中核：PageItems

* `（book_id, edition_id, page_norm）` に対して「正誤（erratum）」と「参考情報（reference）」を表示する。
* PageItem は必ず次を持つ：

  * `item_type`: `erratum` / `reference`
  * `body`: 表示本文（清書である必要はない）
  * `fix`: 正誤の場合は「修正した刷数（fixed_from）」が必須（未修整も表現）
  * `links`: 任意（コミット/PR/外部URL）

### fix（正誤のみ必須）

* 正誤（erratum）には「どの刷から修正済みか」または「未修整」を必ず保持する。
* 版/刷の時系列は `edition_order`（整数）で表す。
* 表示ロジック：

  * `is_fixed=false` → 「最新刷でも未修整」
  * `is_fixed=true` かつ `fixed_from_edition_id=E_k` →

    * `edition_order >= order(E_k)` は修整済み
    * それ以前は未修整

---

## 2. ページ参照（PageRef）

### 要件

* ページは自然数に限定しない（`i, ii, iii, ...` 等）。
* 版ごとにページ順序を別に定義できる。

### 形式

* `page_label`：表示用（ユーザ入力）
* `page_norm`：横断検索キー（NormalizePageLabelで生成）
* `page_sort`：版内の順序（任意）

### NormalizePageLabel（純関数）

* 前後空白除去、連続空白縮約
* ASCII英字は小文字化
* ローマ数字（i,v,x,l,c,d,m のみ）も小文字化してそのまま採用
* 算用数字のみなら先頭ゼロ除去（`0012`→`12`、`0`は`0`）
* それ以外は小文字化＋空白正規化のみ

---

## 3. 認証・権限

* 閲覧：匿名
* 書き込み：GitHub OAuth
* 編集者機能：GitHub numeric user id の allowlist（設定ファイルまたは環境変数）

セッション：

* サーバ署名Cookie（HMAC）
* CSRF対策：CSRFトークンをフォームに埋め込み（TS側で取得して送る）

---

## 4. DB（SQLite）スキーマ

### books

* `id` TEXT PK（slug）
* `title` TEXT
* `created_at`, `updated_at` TEXT（ISO8601）

### editions

* `id` TEXT PK
* `book_id` TEXT FK
* `label` TEXT
* `edition_order` INTEGER NOT NULL
* `page_count_hint` INTEGER NULL
* `created_at`, `updated_at`

### pages

* `edition_id` TEXT
* `page_norm` TEXT
* `page_label` TEXT
* `page_sort` INTEGER NULL
* PK `(edition_id, page_norm)`
* `created_at`, `updated_at`

### items

* `id` TEXT PK（ULID推奨）
* `edition_id` TEXT
* `page_norm` TEXT
* `item_type` TEXT CHECK('erratum','reference')
* `body` TEXT
* `is_fixed` INTEGER NOT NULL DEFAULT 0
* `fixed_from_edition_id` TEXT NULL（is_fixed=1のとき必須）
* `created_by`, `updated_by` TEXT NULL（GitHub user id等）
* `created_at`, `updated_at`

アプリ側制約：

* `item_type='erratum'` は `is_fixed` 必須
* `is_fixed=1` は `fixed_from_edition_id` 必須
* `item_type='reference'` は fix入力UIを出さない

### posts（会話）

* `id` TEXT PK
* `edition_id` TEXT
* `page_norm` TEXT
* `item_id` TEXT NULL（NULLはページ全体）
* `body` TEXT
* `created_by` TEXT
* `created_at` TEXT

### links

* `id` TEXT PK
* `target_type` TEXT CHECK('item','page')
* `target_id` TEXT（item.id または `edition_id|page_norm`）
* `url` TEXT
* `label` TEXT
* `created_by` TEXT NULL
* `created_at` TEXT

---

## 5. APIと画面（SSR + TS補助）

### 方針

* HTMLはサーバレンダリング（Goの `html/template`）
* TypeScriptは「入力補助」「非同期更新（重複確認の強化）」「UIの最小改善」に限定
* バンドラ不要を優先（`tsc` でES2017程度へコンパイルし、`static/app.js` を配信）

### 画面

1. 書籍トップ

* `GET /b/{book_id}`
* Edition一覧
* ページ横断検索フォーム（page_label入力）

2. 版/刷のページ（重要：投稿前の既存表示）

* `GET /b/{book_id}/e/{edition_id}/p/{page_label}`
* `page_norm` を計算し `pages` を upsert
* PageItems（erratum/reference）を表示
* フォーム（ログイン時のみ）：

  * 新規PageItem追加（type/body、erratumの場合fix）
  * 新規post（ページ全体 or 特定item）
* TS要件：

  * フォーム入力中に既存PageItemsを折りたたみ/展開
  * 「類似する既存項目」への軽い警告（任意：サーバAPIで全文検索、ただし必須ではない）

3. ページ横断（page_normで全Edition）

* `GET /b/{book_id}/p/{page_label}`
* 全Editionの該当ページを edition_order順に表示
* 各Editionページへのリンク

4. 版/刷の正誤一覧

* `GET /b/{book_id}/e/{edition_id}/errata`
* `item_type='erratum'` を page_sort優先で表示

5. 全版全刷の正誤一覧

* `GET /b/{book_id}/errata?group=edition|page`
* HTML表示

### エクスポート

* `GET /export/{book_id}/errata.json`
* `GET /export/{book_id}/errata.csv`
* `GET /export/{book_id}/errata.md`

### 書き込み（POST）

* `POST /items`（作成）
* `POST /items/{id}/edit`（編集者）
* `POST /posts`（会話）
* `POST /links`（外部参照）
* `POST /editions`（編集者：版追加）

---

## 6. TypeScript（最小要件）

* `static/ts/app.ts` を `tsc` で `static/app.js` に出力
* 使うAPI：Fetch、DOM操作のみ（React等不要）
* 実装する機能（必須）

  * CSRFトークンをmetaから取得しPOSTに付与（フォーム送信がfetchの場合）
  * 投稿フォームの送信後のエラー表示（サーバからJSONで返す場合）
* 実装する機能（任意）

  * 入力中の重複警告：既存PageItemsの本文と入力本文の簡易比較（substring/トークン一致など）

---

## 7. Goプロジェクト構成

* `cmd/app/main.go`
* `internal/http/`（router, handlers）
* `internal/templates/`
* `internal/db/`（SQLite, migrations）
* `internal/model/`
* `internal/auth/`（GitHub OAuth, session, allowlist, csrf）
* `internal/page/normalize.go`
* `db/migrations/*.sql`
* `static/`（css, app.js）

依存は最小：

* router：`net/http` + `chi`（任意）
* SQLiteドライバ：`modernc.org/sqlite`（CGO不要）または `mattn/go-sqlite3`（CGOあり）
* OAuth：標準+軽量ライブラリ（`golang.org/x/oauth2`）

---

## 8. AWSデプロイ設計（SQLite前提）

SQLiteは「単一ノード＋永続ディスク」が前提。AWSでこれを満たす現実的な選択肢は以下。

### 8.1 第一候補：EC2 + EBS（推奨）

* EC2（小型）にアプリを常駐
* DBファイルは EBS 上（例 `/var/lib/errata/app.db`）
* リバースプロキシ：Caddyまたはnginx
* TLS：ACMはALB終端が前提なので、この構成ではCaddyの自動TLSまたはnginx+certbot
* バックアップ：EBSスナップショット（定期）

利点：SQLite運用が最も素直。構成が単純。

### 8.2 代替：ECS on EC2 + EBSマウント

* コンテナ化はできるが、結局単一タスク固定＋永続ボリュームが必要
* 設計は複雑化するが、運用をコンテナに寄せたい場合の選択肢

### 8.3 非推奨：Fargate / Lambda

* ローカル永続ストレージ前提のSQLiteと相性が悪い
* EFSでSQLiteを置くのも可能だが、SQLiteのロック特性と分散FSの相性が悪く、単純でなくなる

本仕様では **EC2 + EBS** を標準デプロイとして前提にする。

---

## 9. AWSデプロイ手順（成果物に含める）

### 9.1 方式

* バイナリデプロイ（SCPまたはS3経由）
* `systemd` で常駐
* Caddy（推奨）でTLS終端 + リバプロ

### 9.2 必要なAWSリソース

* EC2（例：t4g.small 等。ARMにするならGoは問題なし）
* EBS（gp3）
* セキュリティグループ：80/443（公開）、22（管理IP制限）
* Route 53（ドメイン運用する場合）
* （任意）CloudWatch Logs/Agent

### 9.3 環境変数（/etc/errata/env）

* `BASE_URL=https://...`
* `LISTEN_ADDR=127.0.0.1:8080`
* `DB_PATH=/var/lib/errata/app.db`
* `SESSION_HMAC_KEY=...`
* `GITHUB_CLIENT_ID=...`
* `GITHUB_CLIENT_SECRET=...`
* `EDITOR_ALLOWLIST=...`

### 9.4 systemd unit（例をDEPLOY.mdに記載）

* `ExecStart=/usr/local/bin/errata -db ${DB_PATH} -listen ${LISTEN_ADDR}`
* `Restart=always`

### 9.5 バックアップ

* EBSスナップショットを EventBridge + Lambda で定期実行、またはAWS Backupで管理
* 併せて「DBファイルをアプリがオンラインバックアップしてS3へ置く」機能は任意（必須ではない）

---

## 10. 受け入れ基準（必須）

* `i`/`I` が同一ページとして横断で集約される（page_norm）
* 版/刷＋ページにPageItemsが作成・表示できる
* 正誤（erratum）は必ず「未修整/修正済み（どの刷から）」を保持し表示できる
* 投稿画面は必ず既存PageItemsをフォームより上に表示する
* `/e/{edition}/errata` と `/b/{book}/errata`（2モード）が動く
* JSON/CSV/MDエクスポートが取れる
* 匿名閲覧、GitHubログインで投稿、allowlistで編集者機能が制限される
* EC2 + EBS + systemd + Caddy の手順が `DEPLOY.md` に具体化されている

---

## 11. 作業順（コード生成AI向け）

1. migrations実装 + 起動時適用
2. NormalizePageLabel + テスト
3. 認証（GitHub OAuth）+ セッション + CSRF
4. 基本画面（書籍/版/ページ表示、横断ページ）
5. items作成 + erratumのfix入力/表示
6. 一覧（版別、全体group切替）
7. links、posts
8. export（json/csv/md）
9. TypeScript導入（tscでビルド、最低限のUI補助）
10. AWSデプロイ一式（DEPLOY.md、systemd、Caddy設定、EBS配置、バックアップ）

---

## 12. 成果物（必須ファイル）

* `README.md`（ローカル起動、tscビルド、ENV）
* `DEPLOY.md`（EC2/EBS/Caddy/systemd/バックアップ）
* `db/migrations/*.sql`
* Goソース一式
* `static/ts/app.ts` とビルド結果 `static/app.js`
* テスト（NormalizePageLabel、fix表示ロジック）

以上の仕様で実装を行う。
