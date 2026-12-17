# Goで始める OAuth 2.0 と OpenID Connect

技術書典向け書籍のサンプルコード。学習用のコードであり、読みやすさと仕様との対応のわかりやすさを最優先している。

## ディレクトリ構成

```
ch02/                  # 第2章：OAuth 2.0 の仕組み
ch03/                  # 第3章：OAuth 2.1 の全体像
ch04/                  # 第4章：OpenID Connect
ch05/                  # 第5章：設定漏れから学ぶ OAuth セキュリティ
  cmd/
    authz-server/      # 認可サーバー（4章以降は OP を兼ねる）
    client/            # クライアント（4章以降は RP を兼ねる）
    resource-server/   # リソースサーバー
shared/                # 章をまたいで変わらない部分
docs/
  spec-map.md          # 仕様と実装の対応表
  specs/               # 参照する仕様のテキスト（コミットしない）
```

## セットアップ

[mise](https://mise.jdx.dev/) を使用する。

```bash
mise install
```

## コマンド

```bash
mise run fetch-specs   # 仕様のテキストを docs/specs/ に取得
mise run lint          # golangci-lint と govulncheck
mise run test          # テスト
```

## ホスト名

Cookie がポート番号では分かれないため、以下のホスト名を使用する。

- `as.localhost` - 認可サーバー（Authorization Server）
- `client.localhost` - クライアント
- `rs.localhost` - リソースサーバー（Resource Server）

## 参照する仕様

- RFC 6749 - OAuth 2.0
- RFC 6750 - Bearer Token Usage
- RFC 7636 - PKCE
- RFC 9700 - OAuth 2.0 Security BCP
- OAuth 2.1 (draft-ietf-oauth-v2-1-16)
- OpenID Connect Core 1.0
- OpenID Connect Discovery 1.0

詳細は `docs/spec-map.md` を参照。
