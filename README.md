# 神経衰弱

Go と Ebiten で作った、8組・16枚の神経衰弱ゲームです。タイトル画面から開始し、全ペアを見つけると結果画面が表示されます。

## 起動方法

Go 1.24 以降を用意して、プロジェクトのディレクトリで実行します。

```sh
go run .
```

## 操作方法

- タイトル画面: `Enter`、`Space` またはクリックで開始
- ゲーム中: カードをクリックしてめくる
- ゲーム中: `R` で最初からやり直す
- ゲーム中・結果画面: `Esc` でタイトルに戻る
- 結果画面: `Enter`、`Space` またはクリックでもう一度遊ぶ

不一致のカードは約0.8秒後に伏せられ、一致したカードは表向きのまま残ります。

## 使用ライブラリ・素材

- [Ebiten](https://github.com/hajimehoshi/ebiten) — ゲーム描画・入力
- [pgfsm](https://github.com/PenguinCabinet/pgfsm) — タイトル、ゲーム、結果画面の状態遷移
- [playing-cards-images](https://github.com/PenguinCabinet/playing-cards-images) — 同梱したカード画像8種（各画像を2枚ずつ使用）
- M+ 1p font — Ebiten のサンプルリソースに含まれる日本語フォント
