# Seigo - Production Deployment Guide (Fly.io)

本ガイドでは、Fly.ioを使用してSeigoを無料でデプロイする方法を説明します。

## なぜFly.ioか？

**コストをかけずに運用できる選択肢の比較：**

| サービス | 月額コスト | SQLite対応 | 無料枠 | 備考 |
|---------|-----------|-----------|--------|------|
| **Fly.io** | **無料** | **○** | 3 VMs + 3GB永続ストレージ | **推奨** |
| Heroku | $7〜 | × | 廃止 | PostgreSQL必須 |
| Railway | $5クレジット | ○ | 制限あり | クレジットカード必須 |
| Render | 無料 | △ | スリープあり | PostgreSQL推奨 |
| AWS Lambda | 従量課金 | × | 100万リクエスト/月 | DB別途必要 |
| GCP Cloud Run | 従量課金 | △ | 200万リクエスト/月 | DB別途必要 |

**Fly.ioの無料枠（Hobby Plan）：**
- 最大3つの共有CPU VM（shared-cpu-1x: 256MB RAM）
- 3GBの永続ボリュームストレージ
- 160GBアウトバウンド転送/月
- カスタムドメイン対応
- 自動SSL証明書（Let's Encrypt）

小規模な書籍正誤管理システムなら、**完全に無料で運用可能**です。

## 前提条件

### 必要なもの

- GitHubアカウント
- クレジットカード（Fly.ioの登録に必要だが、無料枠内なら課金されない）
- ローカルにGitがインストールされていること

### インストールするツール

```bash
# flyctl (Fly.io CLI) のインストール
curl -L https://fly.io/install.sh | sh

# パスを通す
echo 'export FLYCTL_INSTALL="/home/YOUR_USER/.fly"' >> ~/.bashrc
echo 'export PATH="$FLYCTL_INSTALL/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc

# インストール確認
flyctl version
```

## デプロイ手順

### 1. Fly.ioアカウント作成とログイン

```bash
# ブラウザでサインアップ
flyctl auth signup

# または既存アカウントでログイン
flyctl auth login
```

### 2. GitHub OAuth App作成

1. https://github.com/settings/developers にアクセス
2. 「OAuth Apps」→「New OAuth App」
3. 設定：
   - **Application name**: `Seigo Production`
   - **Homepage URL**: `https://your-app-name.fly.dev`（後で設定するアプリ名）
   - **Authorization callback URL**: `https://your-app-name.fly.dev/auth/callback`
4. Client IDとClient Secretをメモ

### 3. プロジェクトの準備

```bash
cd /path/to/seigo

# Dockerfileを使用するため、flyctl initを実行
flyctl launch --no-deploy

# プロンプトに従って入力：
# - アプリ名を入力（例: seigo-yourname）
# - リージョンを選択（Tokyo: nrt）
# - PostgreSQLは「No」を選択（SQLiteを使うため）
# - Redis/Upstashは「No」を選択
# - 今すぐデプロイは「No」を選択
```

### 4. 環境変数の設定

```bash
# アプリ名を変数に設定（前のステップで決めた名前）
export APP_NAME="your-app-name"

# Session HMACキーを生成
export SESSION_HMAC_KEY=$(openssl rand -hex 32)

# 環境変数を設定
flyctl secrets set \
  GITHUB_CLIENT_ID="your_github_client_id" \
  GITHUB_CLIENT_SECRET="your_github_client_secret" \
  GITHUB_REDIRECT_URL="https://${APP_NAME}.fly.dev/auth/callback" \
  SESSION_HMAC_KEY="$SESSION_HMAC_KEY" \
  --app $APP_NAME

# 確認
flyctl secrets list --app $APP_NAME
```

### 5. 永続ボリュームの作成

SQLiteデータベース用の永続ストレージを作成：

```bash
# 1GBの永続ボリュームを作成（無料枠は3GBまで）
flyctl volumes create seigo_data \
  --region nrt \
  --size 1 \
  --app $APP_NAME

# 確認
flyctl volumes list --app $APP_NAME
```

### 6. fly.toml設定の確認・編集

`fly.toml`ファイルを以下のように編集：

```toml
app = "your-app-name"
primary_region = "nrt"

[build]

[env]
  DB_PATH = "/data/seigo.db"
  LISTEN_ADDR = "0.0.0.0:8080"

[http_service]
  internal_port = 8080
  force_https = true
  auto_stop_machines = true
  auto_start_machines = true
  min_machines_running = 0

[[mounts]]
  source = "seigo_data"
  destination = "/data"

[[vm]]
  memory = '256mb'
  cpu_kind = 'shared'
  cpus = 1
```

### 7. デプロイ

```bash
# 初回デプロイ
flyctl deploy --app $APP_NAME

# デプロイの進行状況を確認
flyctl status --app $APP_NAME

# ログを確認
flyctl logs --app $APP_NAME
```

### 8. アクセス確認

```bash
# ブラウザで開く
flyctl open --app $APP_NAME

# または直接URLにアクセス
# https://your-app-name.fly.dev
```

## カスタムドメインの設定（オプション）

独自ドメインを使用する場合：

```bash
# ドメインを追加
flyctl certs create your-domain.com --app $APP_NAME

# SSL証明書の状態を確認
flyctl certs show your-domain.com --app $APP_NAME

# DNSレコードの設定指示が表示されるので、
# ドメインレジストラで以下を設定：
# - A レコード: your-domain.com → Fly.ioのIPアドレス
# - AAAA レコード: your-domain.com → Fly.ioのIPv6アドレス
# - CNAME レコード: www → your-app-name.fly.dev
```

DNS設定後、GitHub OAuth AppのURLも更新してください：
- Homepage URL: `https://your-domain.com`
- Callback URL: `https://your-domain.com/auth/callback`

## 運用とメンテナンス

### ログの確認

```bash
# リアルタイムログ
flyctl logs --app $APP_NAME

# 過去のログ
flyctl logs --app $APP_NAME -n 100
```

### アプリケーションの更新

```bash
# コードを修正した後
git add .
git commit -m "Update application"

# 再デプロイ
flyctl deploy --app $APP_NAME
```

### スケーリング

トラフィックが増えた場合：

```bash
# VMのメモリを増やす（有料）
flyctl scale memory 512 --app $APP_NAME

# VMの数を増やす（無料枠は3台まで）
flyctl scale count 2 --app $APP_NAME
```

### データベースのバックアップ

```bash
# SSHでVMに接続
flyctl ssh console --app $APP_NAME

# バックアップを作成
sqlite3 /data/seigo.db ".backup /data/seigo-backup-$(date +%Y%m%d).db"

# ローカルにダウンロード
exit
flyctl ssh sftp get /data/seigo-backup-*.db --app $APP_NAME

# または、flyctl経由で直接バックアップ
flyctl ssh console -C "sqlite3 /data/seigo.db '.dump'" --app $APP_NAME > backup.sql
```

### 自動バックアップの設定

定期的なバックアップ用にGitHub Actionsを使用：

`.github/workflows/backup.yml`:
```yaml
name: Database Backup
on:
  schedule:
    - cron: '0 2 * * *'  # 毎日2:00 UTC
  workflow_dispatch:

jobs:
  backup:
    runs-on: ubuntu-latest
    steps:
      - name: Install flyctl
        uses: superfly/flyctl-actions/setup-flyctl@master

      - name: Backup database
        env:
          FLY_API_TOKEN: ${{ secrets.FLY_API_TOKEN }}
        run: |
          flyctl ssh console -a your-app-name \
            -C "sqlite3 /data/seigo.db '.dump'" > backup-$(date +%Y%m%d).sql

      - name: Upload backup
        uses: actions/upload-artifact@v3
        with:
          name: database-backup
          path: backup-*.sql
          retention-days: 30
```

FLY_API_TOKENの取得：
```bash
flyctl auth token
# 出力されたトークンをGitHubのSecretsに登録
```

### データベースの復元

```bash
# ローカルからバックアップをアップロード
flyctl ssh console --app $APP_NAME

# VM内で
cd /data
# バックアップファイルをアップロード（別のターミナルから）
flyctl ssh sftp shell --app $APP_NAME
put backup.sql

# VMに戻って復元
sqlite3 seigo.db < backup.sql

# または.dumpから復元
mv seigo.db seigo.db.old
sqlite3 seigo.db ".read backup.sql"
```

### モニタリング

```bash
# アプリケーションの状態
flyctl status --app $APP_NAME

# リソース使用状況
flyctl vm status --app $APP_NAME

# メトリクス（Grafanaダッシュボード）
flyctl dashboard metrics --app $APP_NAME
```

## トラブルシューティング

### アプリが起動しない

```bash
# ログを確認
flyctl logs --app $APP_NAME

# VMに直接接続してデバッグ
flyctl ssh console --app $APP_NAME

# 環境変数を確認
flyctl secrets list --app $APP_NAME
```

### データベースが見つからない

```bash
# ボリュームがマウントされているか確認
flyctl ssh console --app $APP_NAME
ls -la /data

# ボリュームの状態を確認
flyctl volumes list --app $APP_NAME
```

### メモリ不足

256MBで不足する場合：

```bash
# メモリを512MBに増やす（有料になる可能性あり）
flyctl scale memory 512 --app $APP_NAME

# または、不要なプロセスを停止
# auto_stop_machinesがtrueなら、アイドル時に自動停止
```

### OAuth認証が失敗する

1. GitHub OAuth AppのCallback URLが正しいか確認
2. GITHUB_CLIENT_IDとGITHUB_CLIENT_SECRETが正しく設定されているか確認
   ```bash
   flyctl secrets list --app $APP_NAME
   ```
3. GITHUB_REDIRECT_URLが正しいか確認

### デプロイが遅い

```bash
# ビルドキャッシュをクリア
flyctl deploy --no-cache --app $APP_NAME
```

## コスト管理

### 無料枠の確認

```bash
# 使用状況を確認
flyctl dashboard billing

# アプリのリソース使用状況
flyctl vm status --app $APP_NAME
```

### 無料枠を超えないためのTips

1. **VM数を3台以内に保つ**
   ```bash
   flyctl scale count 1 --app $APP_NAME
   ```

2. **ボリュームサイズを3GB以内に保つ**
   ```bash
   # 現在のサイズを確認
   flyctl ssh console -C "du -sh /data" --app $APP_NAME
   ```

3. **auto_stop_machinesを有効にする**（fly.tomlに既に設定済み）
   - アイドル時に自動停止してリソースを節約

4. **転送量を監視**
   - 160GB/月の無料枠
   - 静的ファイルはCDN経由で配信を検討（Cloudflare無料プラン等）

### アラート設定

```bash
# メール通知を設定
flyctl dashboard alerts
# ブラウザでアラート設定画面が開く
```

## セキュリティ

### アクセス制限

特定のIPからのみアクセスを許可したい場合：

```bash
# SSHでVM接続し、iptablesで設定
flyctl ssh console --app $APP_NAME

# または、nginx等をリバースプロキシとして追加
```

### シークレットの管理

```bash
# シークレットの更新
flyctl secrets set NEW_SECRET="value" --app $APP_NAME

# シークレットの削除
flyctl secrets unset OLD_SECRET --app $APP_NAME
```

### SSL証明書

Fly.ioは自動でLet's EncryptのSSL証明書を発行・更新します。

```bash
# 証明書の状態を確認
flyctl certs list --app $APP_NAME
flyctl certs show your-domain.com --app $APP_NAME
```

## CI/CD設定（GitHub Actions）

自動デプロイを設定する場合：

`.github/workflows/deploy.yml`:
```yaml
name: Deploy to Fly.io
on:
  push:
    branches: [main]

jobs:
  deploy:
    name: Deploy app
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - uses: superfly/flyctl-actions/setup-flyctl@master

      - name: Deploy to Fly.io
        env:
          FLY_API_TOKEN: ${{ secrets.FLY_API_TOKEN }}
        run: flyctl deploy --remote-only --app your-app-name
```

## パフォーマンス最適化

### データベース最適化

定期的にVACUUMを実行：

```bash
flyctl ssh console --app $APP_NAME
sqlite3 /data/seigo.db "VACUUM;"
sqlite3 /data/seigo.db "ANALYZE;"
```

### 静的ファイルのキャッシュ

Goアプリケーション側でキャッシュヘッダーを設定（既に実装済み）。

## 高度な設定

### 複数リージョンへのデプロイ

グローバルなユーザーがいる場合：

```bash
# 追加リージョンを設定
flyctl regions add sin lhr --app $APP_NAME

# VMを増やす
flyctl scale count 3 --app $APP_NAME
```

注意: 無料枠は3 VMまでなので、リージョン分散すると各リージョン1台ずつになります。

### ヘルスチェック

fly.tomlにヘルスチェックを追加：

```toml
[[services]]
  internal_port = 8080
  protocol = "tcp"

  [[services.ports]]
    handlers = ["http"]
    port = 80
    force_https = true

  [[services.ports]]
    handlers = ["tls", "http"]
    port = 443

  [[services.tcp_checks]]
    grace_period = "10s"
    interval = "15s"
    restart_limit = 0
    timeout = "2s"

  [[services.http_checks]]
    interval = "30s"
    timeout = "5s"
    grace_period = "10s"
    method = "GET"
    path = "/"
```

## まとめ

### デプロイチェックリスト

- [ ] flyctl インストール
- [ ] Fly.io アカウント作成
- [ ] GitHub OAuth App 作成
- [ ] `flyctl launch` 実行
- [ ] 環境変数設定（secrets）
- [ ] 永続ボリューム作成
- [ ] fly.toml 設定確認
- [ ] `flyctl deploy` 実行
- [ ] アプリケーションアクセス確認
- [ ] GitHub認証テスト
- [ ] 書籍作成テスト
- [ ] バックアップ設定

### コスト試算

**無料枠内での運用（月額 $0）:**
- VM: shared-cpu-1x × 1台 (256MB RAM)
- ストレージ: 1GB永続ボリューム
- 転送量: 月間数GB程度（小規模利用）

**トラフィック増加時（月額 ~$5-10）:**
- VM: shared-cpu-1x × 2-3台
- ストレージ: 1-2GB
- 転送量: 〜100GB/月

### サポート情報

- Fly.io公式ドキュメント: https://fly.io/docs/
- Fly.ioコミュニティ: https://community.fly.io/
- 問題報告: プロジェクトのGitHubリポジトリ

### 次のステップ

1. このガイドに従ってデプロイ
2. 実際に運用してみる
3. トラフィックを監視
4. 必要に応じてスケール調整
5. バックアップを定期的に取得

**重要**: 無料枠を超えそうな場合は、事前にアラートを設定し、コストを監視してください。
