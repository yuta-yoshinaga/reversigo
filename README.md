# ReversiGo

[![CI](https://github.com/yuta-yoshinaga/reversigo/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/yuta-yoshinaga/reversigo/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/yuta-yoshinaga/reversigo)](https://github.com/yuta-yoshinaga/reversigo/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

ブラウザで遊べるリバーシです。ルールの判定と CPU の思考は、Go で書いたサーバーが行います。

**[遊んでみる](https://reversigo.onrender.com/)**（しばらくアクセスがないとサーバーが止まるため、最初の表示に時間がかかることがあります）

<img src="docs/images/board.png" alt="対局中の画面" width="480">

## できること

- CPU との対戦（弱い・普通・やや強い・強い、先手か後手を選択）と、1 台での二人対戦
- 6×6 から 16×16 までの盤
- 置ける場所と、裏返せる石の数の表示（アシストモード）
- 直前に置かれた石の印と、CPU の強さごとの戦績（最後まで打った対局だけを数えます）
- 待った（1 手戻す。CPU との対局では自分の番まで戻ります。使った対局は戦績に数えません）
- 棋譜の表示
- ゲームの速さの変更と、終了アニメーションの切り替え
- キーボードでの操作。盤の上では矢印キーで動き、Enter で石を置きます
- 石、マス、枠線の色と、17 種類のテーマの変更
- 対局の再開。ページを再読み込みしても、サーバーが再起動しても、同じブラウザなら続きから遊べます

設定と戦績はブラウザに保存されます。アシストモード、ゲームスピード、ゲーム終了アニメ、テーマ、色は、対局を続けたまま変えられます。ほかの設定を変えると、確認のあとで新しい対局が始まります。

## 動かし方

### Go で動かす

Go 1.21 以降が必要です。`go.mod` で指定した版の Go は自動でダウンロードされます。

```sh
git clone https://github.com/yuta-yoshinaga/reversigo.git
cd reversigo
PORT=8080 go run ./cmd/server
```

<http://localhost:8080/> を開きます。`public/` を読み込むため、リポジトリの直下で実行してください。`PORT` を省略すると 80 番ポートを使います。

### Docker で動かす

```sh
docker build -t reversigo .
docker run --rm -p 8080:8080 reversigo
```

## 仕組み

ブラウザは、押されたマスの座標をサーバーに送ります。サーバーは石を置けるかを判定し、CPU の手まで進めて、描画の指示を JSON で返します。対局はサーバーのセッションに保存し、再起動で失われたときのために Cookie にも保存します。

サーバーは Clean Architecture で構成しています。

パッケージと関数の説明は [API ドキュメント](https://yuta-yoshinaga.github.io/reversigo/) で読めます。`develop` にマージするたびに更新されます。

| 場所 | 役割 |
|---|---|
| `cmd/server/` | 起動処理 |
| `internal/domain/` | リバーシのルール、CPU、対局の状態 |
| `internal/usecase/` | 対局の操作 |
| `internal/adapter/` | リクエストの解釈と JSON への変換 |
| `internal/infrastructure/` | HTTP サーバーとセッション |
| `public/` | 画面（HTML、CSS、jQuery） |

詳しい説明は次の場所にあります。

| 資料 | 内容 |
|---|---|
| [docs/architecture.md](docs/architecture.md) | 構成と処理の流れ |
| [docs/page-server-contract.md](docs/page-server-contract.md) | 画面とサーバーのやり取り |
| [docs/adr/](docs/adr/README.md) | 設計の判断とその理由 |

## ほかの版

同じリバーシを、ほかの言語でも作っています。

[Rust](https://github.com/yuta-yoshinaga/reversirust) ／ [Zig](https://github.com/yuta-yoshinaga/reversizig) ／ [Kotlin](https://github.com/yuta-yoshinaga/reversikotlin) ／ [Swift](https://github.com/yuta-yoshinaga/reversiswift) ／ [Elixir](https://github.com/yuta-yoshinaga/reversielixir) ／ [Haskell](https://github.com/yuta-yoshinaga/reversihaskell) ／ [Ruby](https://github.com/yuta-yoshinaga/reversiruby) ／ [PHP](https://github.com/yuta-yoshinaga/reversiphp) ／ [Python](https://github.com/yuta-yoshinaga/ReversiPython) ／ [Java](https://github.com/yuta-yoshinaga/reversijava) ／ [Java（Spring Boot）](https://github.com/yuta-yoshinaga/reversispring) ／ [Node.js](https://github.com/yuta-yoshinaga/reversinodejs) ／ [ASP.NET Core](https://github.com/yuta-yoshinaga/ReversiAspDotNetCore) ／ [C](https://github.com/yuta-yoshinaga/reversic) ／ [C++](https://github.com/yuta-yoshinaga/reversicplusplus) ／ [D](https://github.com/yuta-yoshinaga/reversid) ／ [Objective-C](https://github.com/yuta-yoshinaga/reversiobjectivec) ／ [COBOL](https://github.com/yuta-yoshinaga/reversicobol)

黒、白、青、赤の 4 色で遊ぶ版もあります。

[4 色の Java](https://github.com/yuta-yoshinaga/reversi4colorjava) ／ [4 色の PHP](https://github.com/yuta-yoshinaga/reversi4colorphp)

PC に入れて遊ぶアプリもあります。

2 色: [Electron（Windows・Mac・Linux）](https://github.com/yuta-yoshinaga/electron_reversi) ／ [WPF（Windows）](https://github.com/yuta-yoshinaga/reversiwpf) ／ [Windows Forms（Windows）](https://github.com/yuta-yoshinaga/reversiform)

4 色: [Electron（Windows・Mac・Linux）](https://github.com/yuta-yoshinaga/electron_reversi4color) ／ [WPF（Windows）](https://github.com/yuta-yoshinaga/reversi4colorwpf) ／ [Windows Forms（Windows）](https://github.com/yuta-yoshinaga/reversi4colorform)

どの版も、このリポジトリの画面を使っています。使い方は [画面とサーバーのやり取り](docs/page-server-contract.md#other-versions)、理由は [ADR-0004](docs/adr/0004-shared-page.md) にあります。

## 開発

| コマンド | 内容 |
|---|---|
| `go test ./...` | テスト |
| `cd e2e && npm ci && npx playwright install chromium webkit && npm test` | ブラウザのテスト（Node.js が必要） |
| `golangci-lint run ./...` | 静的解析（[golangci-lint](https://golangci-lint.run/) v2.16.0） |
| `go build -o app ./cmd/server` | ビルド |

変更は `develop` 向けの Pull Request で送ってください。CI のチェックに通るとマージできます。公開する名前には、godoc 用のコメントを英語で付けてください。ないと静的解析で失敗します。

ほかのコマンドと開発の決まりは [CLAUDE.md](CLAUDE.md) にあります。

`develop` を `master` にマージすると、[本番環境](https://reversigo.onrender.com/)に反映され、[Release](https://github.com/yuta-yoshinaga/reversigo/releases) も作られます。

## コントリビューション

コントリビューション歓迎です！手順は [CONTRIBUTING.md](CONTRIBUTING.md) を参照してください。

1. Fork する
2. `develop` からブランチを作る (`git switch -c feat/amazing-feature`)
3. コミットする (`git commit -m 'feat: add amazing feature'`)
4. push する (`git push origin feat/amazing-feature`)
5. `develop` へ Pull Request を送る

## ライセンス

[MIT](LICENSE)
