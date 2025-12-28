# Deployment Files

本ディレクトリには、Seigoのデプロイに関連するファイルが含まれています。

## Fly.io デプロイ（推奨）

**無料で運用できる**Fly.ioへのデプロイを推奨します。

### 必要なファイル

- `../Dockerfile` - Fly.ioで使用するコンテナイメージ定義
- `../fly.toml.example` - Fly.io設定ファイルのテンプレート
- `../.github/workflows/deploy.yml` - 自動デプロイ用GitHub Actions
- `../.github/workflows/backup.yml` - 自動バックアップ用GitHub Actions

### デプロイ手順

詳細は [../DEPLOY.md](../DEPLOY.md) を参照してください。

**クイックスタート：**

```bash
# 1. Fly.io CLIインストール
curl -L https://fly.io/install.sh | sh

# 2. ログイン
flyctl auth login

# 3. アプリケーション初期化
flyctl launch --no-deploy

# 4. fly.toml.exampleをコピーしてカスタマイズ
cp fly.toml.example fly.toml
# アプリ名を編集

# 5. シークレット設定
flyctl secrets set \
  GITHUB_CLIENT_ID="your_id" \
  GITHUB_CLIENT_SECRET="your_secret" \
  SESSION_HMAC_KEY="$(openssl rand -hex 32)"

# 6. 永続ボリューム作成
flyctl volumes create seigo_data --region nrt --size 1

# 7. デプロイ
flyctl deploy
```

### コスト

**無料枠で運用可能：**
- VM: 3台まで（shared-cpu-1x, 256MB RAM）
- ストレージ: 3GBまで
- 転送量: 160GB/月まで

小規模な書籍正誤管理なら完全無料で運用できます。

### 自動デプロイ（GitHub Actions）

1. GitHub リポジトリのSettings → Secrets and variables → Actions
2. `FLY_API_TOKEN` を追加
   ```bash
   # トークンを取得
   flyctl auth token
   ```
3. mainブランチへのpushで自動デプロイされます

### 自動バックアップ

`.github/workflows/backup.yml` により、毎日自動でデータベースバックアップが作成されます。

- スケジュール: 毎日 2:00 UTC (11:00 JST)
- 保存期間: 30日間
- 手動実行も可能

## VPS デプロイ（レガシー）

VPS（自前サーバー）でのデプロイ設定は `legacy-vps/` ディレクトリにあります。

**注意：** VPSデプロイは推奨されません。理由：
- サーバー管理が必要
- SSL証明書の手動管理
- セキュリティアップデートの責任
- 最低でも月額$3-5のコスト

VPSを使う場合は `legacy-vps/README.md` を参照してください。

## トラブルシューティング

### デプロイが失敗する

```bash
# ログを確認
flyctl logs

# ビルドログを確認
flyctl deploy --verbose
```

### データベースにアクセスできない

```bash
# ボリュームの確認
flyctl volumes list

# VMに接続して確認
flyctl ssh console
ls -la /data
```

### 環境変数が反映されない

```bash
# 設定されているか確認
flyctl secrets list

# 再設定
flyctl secrets set KEY="value"
```

## その他のリソース

- [Fly.io公式ドキュメント](https://fly.io/docs/)
- [Fly.ioコミュニティフォーラム](https://community.fly.io/)
- [プロジェクトREADME](../README.md)
- [詳細デプロイガイド](../DEPLOY.md)

## サポート

問題が発生した場合：

1. [DEPLOY.md](../DEPLOY.md) のトラブルシューティングセクションを確認
2. `flyctl logs` でログを確認
3. GitHubリポジトリでIssueを作成
4. Fly.ioコミュニティフォーラムで質問
