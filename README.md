# tinykee

自作キーボード用の、小さなファームウェアです。TinyGo(マイコン向けの Go 言語)で書いていて、マイコン RP2040 で動きます。
[takoyakeeb](https://github.com/takoyakeeb) のキーボードで使っています。キーの割り当ては、Web ツール [tinykeemap](https://github.com/takoyakeeb/tinykeemap) で、ファームを書き直さずに変えられます。

## できること

- レイヤー切り替え(MO / TG / TO、次・前のレイヤー)と、Shift などの修飾キー付きのキー
- キーマップと設定を、本体の Flash に保存する
- LED(WS2812B)と OLED(SSD1306)の表示。使わない機種では外せる
- tinykeemap との通信。キーの並びも、ファームから tinykeemap に送る

## 対応機種

| 機種 | ビルドのタグ | 内容 |
|---|---|---|
| [takoyaki8](https://github.com/takoyakeeb/takoyaki8) | `takoyaki8` | 8キー、LED 4個、OLED |
| [takoyaki0 entry](https://github.com/takoyakeeb/takoyaki0) | `takoyaki0` | 8キー、LED は RP2040-Zero の1個だけ、OLED なし |

どちらも、マイコンは Waveshare RP2040-Zero です。

## 書き込み

### ビルド済みの .uf2 を使う

TinyGo は不要です。`.uf2`(書き込み用のファイル)は、機種ごとのリポジトリのリリースに置いています。自分のキーボードのものをダウンロードしてください。

- [takoyaki8 のリリース](https://github.com/takoyakeeb/takoyaki8/releases)
- [takoyaki0 のリリース](https://github.com/takoyakeeb/takoyaki0/releases)

1. RP2040-Zero の **BOOT ボタンを押しながら**、USB ケーブルで PC につなぐ。
2. `RPI-RP2` という名前のドライブが現れる。
3. `.uf2` を、そのドライブにコピーする。コピーが終わると、自動で再起動する。

### ソースからビルドする

[TinyGo](https://tinygo.org/) と Go が必要です。TinyGo 0.43.0 と Go 1.26.8 で確認しています。

```bash
git clone https://github.com/takoyakeeb/tinykee.git
cd tinykee
tinygo build -target=waveshare-rp2040-zero -tags takoyaki8 -o takoyaki8.uf2 .
```

できた `.uf2` を、上と同じ手順で書き込みます。takoyaki0 のときは、`takoyaki8` を2か所とも `takoyaki0` に変えます。

`-tags` は、どの機種用に作るかの指定で、必須です。付け忘れや打ち間違いのときは、次のエラーで止まります。

```
no model selected: add -tags <keyboard-name> (see model_*.go)
```

`main.go` の `debug` を `true` にすると、キーのイベントがシリアルに出ます。tinykeemap を使うときは、`false` のままにしてください。

## しくみ

「コア」「部品」「機種」の3つに分けています。コアは小さく保ち、機種ごとの違いは、機種のファイルにまとめます。Go のファイルは、すべてリポジトリの直下にあります。

| 区分 | ファイル | 役割 |
|---|---|---|
| コア | `main.go` | 入口。起動時の準備と、メインループ |
| | `config.go` | 機種によらない設定と、INFO の応答 |
| | `scanner.go`、`matrix.go` | キーの読み取り(マトリクス。チャタリングの除去を含む) |
| | `keymap.go`、`keycode.go` | キーマップと、キーコードの定義 |
| | `layer.go`、`mods.go`、`hid.go` | レイヤー切り替え、修飾キー、USB キーボードのキーへの変換 |
| | `protocol.go`、`serial.go` | tinykeemap との通信 |
| | `flash.go`、`cfg.go`、`state.go` | キーマップと設定の保存・読み込み |
| 部品 | `part.go` | 部品の共通の形 |
| | `led.go`、`oled.go` | LED と OLED |
| 機種 | `model_takoyaki8.go`、`model_takoyaki0.go` | 機種ごとの値(ピン、使う部品、キーの並び、初期キーマップなど) |
| | `model_none.go` | タグがないときに、ビルドを止める |

### 機種を足す

例として、`mykb` という機種を足す手順です。読み取り方が COL2ROW(列から行へ電流が流れる向きのダイオード)のマトリクスに対応しています。

1. `model_takoyaki8.go` を写して、`model_mykb.go` を作る。
2. 1行目を `//go:build mykb` に変える。
3. 機種名、ピン、レイヤー数、部品、キーの並び、初期キーマップ、レイヤー名を、自分のキーボードに合わせる。
4. `model_none.go` の1行目にも、`&& !mykb` を足す。足し忘れると、`mykb` のビルドもエラーで止まる。
5. `-tags mykb` を付けてビルドする。

## 通信プロトコル

tinykeemap との通信の仕様は、[docs/protocol.md](docs/protocol.md) にあります。USB シリアルの上で、1行ずつ文字をやり取りします。

## ライセンス

[MIT](LICENSE)。このリポジトリの文書も含みます。キーボードの基板やケースの設計データは、それぞれの機種のリポジトリにあり、ライセンスも別です。
