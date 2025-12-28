# GitHubからのインポート機能

GitHubのissueとして管理していた正誤情報を、現在のシステムにインポートする機能です。

## 概要

- **issueのタイトル**: ページ番号を含む（例: "p.123 エラー", "ページ 45"）
- **issueの本文**: 清書済みの正誤として登録
- **issueのコメント**: 報告（posts）として登録
- **GitHubユーザー**: `gh_ユーザー名` という形式のIDでシステムに登録

## 使い方

### 1. GitHubからエクスポート

まず、エクスポートツールをビルドします：

```bash
cd seigo
go build -o github-export ./cmd/github-export
```

次に、GitHubリポジトリからissueをエクスポートします：

```bash
./github-export -owner LambdaNote -repo errata-typesystems-1-1 -token ghp_YOUR_TOKEN -output export.json
```

#### パラメータ

- `-owner`: GitHubリポジトリのオーナー名
- `-repo`: リポジトリ名
- `-token`: GitHub Personal Access Token（オプションだが、rate limitを避けるために推奨）
- `-output`: 出力ファイル名（デフォルト: export.json）

#### GitHub Personal Access Token の作成

1. https://github.com/settings/tokens にアクセス
2. "Generate new token (classic)" をクリック
3. `public_repo` スコープを選択
4. トークンを生成してコピー

### 2. エクスポートされたデータの確認

`export.json` ファイルが生成されます。構造は以下の通りです：

```json
{
  "repository": "LambdaNote/errata-typesystems-1-1",
  "exported_at": "2025-12-27T04:30:00Z",
  "issues": [
    {
      "issue_number": 1,
      "title": "p.123 変数名の誤り",
      "page_label": "123",
      "body": "変数名が `foo` となっていますが、正しくは `bar` です。",
      "created_at": "2024-01-15T10:30:00Z",
      "author": "octocat",
      "comments": [
        {
          "body": "確認しました。修正が必要です。",
          "author": "another-user",
          "created_at": "2024-01-16T14:20:00Z"
        }
      ]
    }
  ]
}
```

### 3. Webインターフェースからインポート

1. システム管理者でログインします
2. 管理画面（`/admin`）にアクセス
3. 「GitHubからインポート」セクションの「インポートページへ」をクリック
4. または直接 `/admin/import` にアクセス
5. インポート先の書籍と版を選択
6. `export.json` の内容をテキストエリアに貼り付け
7. 「インポート実行」ボタンをクリック

### 4. インポート結果

インポートが完了すると、以下の情報が表示されます：

- 作成されたページ数
- 作成された正誤（errata）数
- 作成された投稿（posts）数
- 作成されたユーザー数

## ページ番号の抽出

issueのタイトルから以下のパターンでページ番号を自動抽出します：

- `p.123` または `p123` → ページ123
- `ページ 45` → ページ45
- `Page 67` → ページ67
- `123` （タイトルの先頭の数字） → ページ123

ページ番号が抽出できなかったissueはスキップされます。

## 注意事項

- **追加のみ**: インポートは既存のデータを上書きしません。同じページに複数の正誤が存在する可能性があります。
- **ユーザーID**: GitHubユーザーは `gh_ユーザー名` という形式のIDで登録されます（実際のGitHub IDは取得できないため）
- **処理時間**: 大量のデータをインポートする場合は時間がかかることがあります
- **権限**: インポート機能はシステム管理者のみ利用できます

## トラブルシューティング

### GitHub API rate limit

トークンなしでエクスポートすると、GitHub APIのrate limitに引っかかる可能性があります。Personal Access Tokenを使用してください。

### ページ番号が抽出できない

issueのタイトルにページ番号が含まれていることを確認してください。含まれていない場合、そのissueはスキップされます。

### インポート後にデータが表示されない

- 正しい書籍と版を選択したか確認してください
- ブラウザをリロードしてキャッシュをクリアしてください
- データベースに正しく登録されているか、管理画面で確認してください
