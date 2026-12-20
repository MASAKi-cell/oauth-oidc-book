## 構成要素 / TODO

- ルーターは不要：Go 1.22 以降の net/http は mux.HandleFunc("POST /token", ...) のようにメソッドとパスを指定できるので、標準ライブラリだけ
- 外部ライブラリは JWT まわりだけにする：github.com/go-jose/go-jose/v4 や golang-jwt/jwt/v5 を使用。署名検証まで自作すると、本の主題から外れてページを取られる。クライアント側の golang.org/x/oauth2 は中身を隠してしまうので、本書の目的なら使わずに自作する。
- Mix-Up 攻撃用に認可サーバーを2つ動かす：同じバイナリを -issuer と -port を変えて2回起動。
- [×] goのリンター導入（`golangci-lint（v2）`）
  - 使用方法はここら辺を参考にする
  - https://speakerdeck.com/sanposhiho/golangci-lintche-di-ru-men
- [ ] github actions ハッシュ固定
- [ ] Dependabot でハッシュを自動更新
- [ ] https://docs.github.com/ja/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets ここ見る
- [ ] govulncheck
  - Go開発者のためのセキュリティに関するベストプラクティスが参考になりそう
  - https://go.dev/doc/security/best-practices
  - govulncheckとDependabotの組み合わせ：
    - https://tech.every.tv/entry/2026/04/23/120000
- [ ] GitHub Actions：
  - lint、テスト、govulncheck を CI で回しておく
- OpenID Foundation の Conformance Suite：
  - 自作した OP が仕様に準拠しているか試る。重いので必須ではありませんが、コラムのネタになる。
- [ ] gitleaks
- [ ] golangci-lint
- [ ] HTTP のログを出すミドルウェア（自作）
  - ：httputil.DumpRequest などでリダイレクトやトークンリクエストをターミナルに出力します。OAuth はやり取りを目で見るのが一番理解しやすい
- [ ] mitmproxy：
  - ブラウザを経由しない通信（トークンエンドポイントへのリクエストなど）
  - 5章の攻撃デモで「攻撃者から何が見えるか」を見せるのに使用
- mise watch：
  - ファイルの変更を検知して再起動できるので、air などを別に入れなくても済む。
- [ ] lefthook：
  - コミット前に lint とテストを自動で走らせます。mise で格納

```go
# mise.toml
[tools]
go = "1.25"   # 執筆時点の最新に合わせて固定

[tasks.as]
run = "go run ./servers/authz-server -issuer http://as.localhost:8080"

[tasks.client]
run = "go run ./servers/client"

[tasks.rs]
run = "go run ./servers/resource-server"

[tasks.up]
depends = ["as", "client", "rs"]

[tools]
golangci-lint = "2"
"go:golang.org/x/vuln/servers/govulncheck" = "latest"

[tasks.lint]
run = ["golangci-lint run ./...", "govulncheck ./..."]
```
