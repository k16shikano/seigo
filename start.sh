#!/bin/bash

# Seigo 起動スクリプト

# 環境変数を読み込む
if [ -f .env ]; then
    export $(grep -v '^#' .env | xargs)
fi

# デフォルト値
DB_PATH=${DB_PATH:-./seigo.db}
LISTEN_ADDR=${LISTEN_ADDR:-127.0.0.1:8080}

echo "=== Seigo 起動 ==="
echo "Database: $DB_PATH"
echo "Listen: $LISTEN_ADDR"
echo ""

# バイナリが存在しない場合はビルド
if [ ! -f ./seigo ]; then
    echo "バイナリが見つかりません。ビルドします..."
    go build -o seigo ./cmd/app
    if [ $? -ne 0 ]; then
        echo "❌ ビルドに失敗しました"
        exit 1
    fi
    echo "✓ ビルド完了"
fi

# 起動
./seigo -db "$DB_PATH" -listen "$LISTEN_ADDR"
