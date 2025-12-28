#!/bin/bash

# 環境変数設定スクリプト
# 使い方: source setup-env.sh

echo "=== Seigo 環境変数設定 ==="

# .envファイルが存在する場合は読み込む
if [ -f .env ]; then
    echo "✓ .env ファイルから環境変数を読み込みます"
    export $(grep -v '^#' .env | xargs)
else
    echo "⚠ .env ファイルが見つかりません"
    echo ""
    echo "以下の手順で設定してください:"
    echo "1. .env.example を .env にコピー"
    echo "   cp .env.example .env"
    echo ""
    echo "2. GitHub OAuth App を作成"
    echo "   https://github.com/settings/developers"
    echo ""
    echo "3. .env ファイルを編集して実際の値を設定"
    echo "   - GITHUB_CLIENT_ID"
    echo "   - GITHUB_CLIENT_SECRET"
    echo "   - SESSION_HMAC_KEY (openssl rand -hex 32 で生成)"
    echo ""
    exit 1
fi

# 必須の環境変数をチェック
if [ -z "$GITHUB_CLIENT_ID" ] || [ "$GITHUB_CLIENT_ID" = "your_client_id_here" ]; then
    echo "❌ GITHUB_CLIENT_ID が設定されていません"
    exit 1
fi

if [ -z "$GITHUB_CLIENT_SECRET" ] || [ "$GITHUB_CLIENT_SECRET" = "your_client_secret_here" ]; then
    echo "❌ GITHUB_CLIENT_SECRET が設定されていません"
    exit 1
fi

if [ -z "$SESSION_HMAC_KEY" ] || [ "$SESSION_HMAC_KEY" = "your_random_hmac_key_here" ]; then
    echo "⚠ SESSION_HMAC_KEY が設定されていません。自動生成します..."
    export SESSION_HMAC_KEY=$(openssl rand -hex 32)
    # .envに書き戻す
    if [ -f .env ]; then
        sed -i "s/^SESSION_HMAC_KEY=.*/SESSION_HMAC_KEY=$SESSION_HMAC_KEY/" .env
        echo "✓ SESSION_HMAC_KEY を .env に保存しました"
    fi
fi

echo ""
echo "✓ 環境変数が正しく設定されました"
echo "  GITHUB_CLIENT_ID: ${GITHUB_CLIENT_ID:0:10}..."
echo "  GITHUB_CLIENT_SECRET: ${GITHUB_CLIENT_SECRET:0:10}..."
echo "  GITHUB_REDIRECT_URL: $GITHUB_REDIRECT_URL"
echo "  SESSION_HMAC_KEY: ${SESSION_HMAC_KEY:0:16}..."
echo ""
echo "サーバーを起動できます:"
echo "  ./seigo -db ./seigo.db"
