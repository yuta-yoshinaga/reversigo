# ReversiGo
リバーシアルゴリズムをGoで実装

## Description
リバーシのアルゴリズムをGoで実装したプロジェクトです。
フロントエンドからクリックされたマスの座標を通知されると、そのマスに置けるか否か、置いた結果のマス状況などをレスポンスするようにサーバーサイドが実装されています。
マスの状況はセッションに保存されており、フロントエンドのGUI設定などはWeb Storageに保存されて、ゲーム開始時にフロントエンドからサーバーへ通知されます。

## Usage

Run locally with `PORT=8080 go run ./cmd/server`, or build the Docker image with `docker build -t reversigo .` and run it with `docker run --rm -p 8080:8080 reversigo`. The application follows Clean Architecture: domain rules are wrapped by use cases and web adapters, while infrastructure provides HTTP, static asset serving, and session persistence; see [docs/architecture.md](docs/architecture.md).

### Install
```sh
git clone https://github.com/yuta-yoshinaga/reversigo.git
cd reversigo
```

### Deploy
[render live](https://reversigo.onrender.com/)
[render dev](https://reversigo-dev.onrender.com/)

## Future Releases
TensorFlowを使って、AIの更新がしたい。

## Contribution
1. Fork it
2. Create your feature branch
3. Commit your changes
4. Push to the branch
5. Create new Pull Request

## License
[MIT](LICENSE)
