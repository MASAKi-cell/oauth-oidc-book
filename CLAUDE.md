# oauth-oidc-go

技術書典向けの書籍「Goで始める OAuth 2.0 と OpenID Connect」のサンプルコード。**学習用**のコードであり読みやすさと仕様との対応のわかりやすさを最優先する。

## 原案（書籍の骨子）の場所

- 原案：`.life/publications/oauth-oidc-book`
- 全体の企画：`./life/publications/oauth-oidc-book/plan.md`
- 章ごとの骨子：`life/publications/oauth-oidc-book/chapters`
- **原案を丸ごと読まない。** 作業する章の骨子だけを読む。

## リポジトリ構成

```text
oauth-oidc-book/
├── go.mod
├── README.md
├── mise.toml            # mise
├── servers/
│   ├── authz-server/    # 認可サーバー（OP も兼ねる）
│   ├── client/          # クライアント（RP）
│   ├── resource-server/ # リソースサーバー
│   └── attacker/        # 攻撃用サーバー（5章）
├── internal/
│   ├── authz/           # authorize / token / jwks / discovery のハンドラ
│   ├── client/
│   ├── resource/
│   ├── pkce/
│   ├── token/           # JWT の発行と検証
│   └── store/           # インメモリの保存先
└── docs/diagrams/       # シーケンス図（Mermaid）
```

## 実装のルール

- 標準ライブラリ中心。ルーターは Go 1.22 以降の `net/http`（`mux.HandleFunc("POST /token", ...)`）を使用。
- サーバー側で OAuth / OIDC のライブラリを使わない（仕組みを見せるのが目的のため）。
- JWT の署名と検証のみ `github.com/go-jose/go-jose/v4` を使用。
- 仕様の要求に対応するコードには、節番号をコメントで書く（例：`// RFC 6749 4.1.2: 認可コードは一度しか使えない（MUST）`）
- 前の章のコードとの差分が小さくなるように書く（本で差分を見せるため）
- 5章の「対策を外した実装」は `-insecure` フラグで切り替える。意図的に危ない箇所には理由付きの `//nolint` を書く
- ホスト名は `as.localhost` / `client.localhost` / `rs.localhost` で分ける（Cookie がポート番号では分かれないため）
- 本番では使わない前提だが、秘密の値はコードに直書きせず、デモ用の値であることを明記する

## 仕様の扱い

- 仕様について答えたり実装したりするときは、`spec-lookup` Skill の手順に従い、**必ず節番号と該当する一文を示す**
- `docs/specs/` で根拠が見つからないことは、推測で補わず「見つからない」と伝える
- OAuth 2.1 はドラフト。参照する版は `docs/spec-map.md` の冒頭に固定してある版を使用する

## コマンド

- ./mise.tomlを参照する
- 章を実装するときは `implement-chapter` Skill を使用する

## 開発環境

- lefthook: コミット前に lint/test が自動実行
- golangci-lint v2: `mise run lint` で実行
- govulncheck: 脆弱性スキャン（CI で自動実行）

## トークン最適化

### 組み込みツール優先（最優先）

Bash 経由のシェルコマンドより Claude Code 組み込みツールの方がトークン効率が良い。以下の対応で使い分けること：

| 操作               | 使うツール | 禁止コマンド          |
| ------------------ | ---------- | --------------------- |
| ファイル読み込み   | `Read`     | `cat`, `head`, `tail` |
| ファイル・パス検索 | `Glob`     | `ls`, `find`          |
| 文字列検索         | `Grep`     | `grep`                |

Bash は上記で対応できない操作（ビルド・テスト・git・デプロイ等）に限定する。

### RTK（シェル出力圧縮）

[RTK (Rust Token Killer)](https://github.com/rtk-ai/rtk) を導入。Bash を使う場合はシェルコマンドの出力を自動圧縮し、トークン消費を削減する。
`rtk init -g` により Claude Code の Bash フックが設定されており、コマンドは自動的に RTK 経由で実行される。
明示的に RTK を使う場合は以下のコマンドを使用すること：

```bash
rtk git status      # git status の圧縮版
rtk git diff        # git diff の圧縮版
rtk git log         # git log の圧縮版
rtk tsc             # TypeScript コンパイルエラーの圧縮版
rtk gain            # トークン削減統計の確認
```

## 破壊的変更の確認

| 操作                                                  | 確認     |
| ----------------------------------------------------- | -------- |
| ファイル編集・作成                                    | なし     |
| `git add` / `git commit`                              | なし     |
| `mkdir` / `cp` / `mv`                                 | なし     |
| `git push` / `git rebase` / `git reset` / `git clean` | **必要** |
| `rm` / `rmdir`                                        | **必要** |

## 秘密情報の扱い

- 秘密情報を含む可能性があるファイルは、読まない・開かない・表示しない・要約しない・編集しないこと。
- 以下のようなファイルは機密扱いとし、アクセスしないこと:
  - 環境変数ファイル: .env, .env.\*
  - 証明書・鍵ファイル: _.pem, _.key, \*.p12 ...
  - クラウド認証: ~/.aws/**, ~/.config/gcloud/** ...
- 実装上必要な場合でも、秘密の値そのものは参照せず、環境変数名だけを前提に進めること。
- 秘密情報の値をチャットに貼るよう要求しないこと。
- 秘密情報の一部（先頭・末尾N文字、マスク済み表示、ハッシュ値など）も表示しないこと。
