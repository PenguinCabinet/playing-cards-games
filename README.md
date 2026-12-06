# トランプゲームの詰め合わせ

Go と Ebiten で作った、AIと対戦できるトランプゲーム集です。神経衰弱とテキサスホールデムを収録しています。

## 素材の取得

カード画像は Git サブモジュールです。リポジトリを初めて取得した場合は、以下を実行してください。

```sh
git submodule update --init --recursive
```

## 起動方法

Go 1.24 以降を用意して、プロジェクトのディレクトリで実行します。

```sh
go run .
```

## 操作方法

- タイトル画面: 「神経衰弱」または「テキサスホールデム」をクリック
- AIレベル選択画面: スライダーをドラッグ、または `←` / `→` で調整して `Enter` で対戦開始（1%刻み）
  - `0%`: 完全ランダム
  - `100%`: 神経衰弱では記憶したペアを必ず狙い、ホールデムでは手札の強さに基づいて行動
  - 神経衰弱では、レベルに応じて記憶しているペアを選ぶ確率が変化
  - テキサスホールデムでは、レベルに応じて手札の強さを考慮する確率が変化
- 神経衰弱: 自分のターンにカードをクリックしてめくる
- テキサスホールデム: 「フォールド」「チェック／コール」「ベット／レイズ」ボタンでアクション
- 対戦中: `R` で現在のゲームをやり直す、`Esc` でタイトルに戻る
- 結果画面: `Enter` / `Space` または「もう一度遊ぶ」で再戦
- 結果画面: `Esc` / `T` または「タイトル画面に戻る」でタイトルへ戻る

神経衰弱は8組のペアを取り合います。テキサスホールデムはブラインド、プリフロップからリバーまでのベッティング、フォールド、ショーダウンに対応しています。ベット／レイズは $40 刻みで、複数ハンドを続け、どちらかの持ち金が0になった時点で勝敗が決まります。

テキサスホールデムの基本進行とヘッズアップ時の手番は一般的なルールに合わせています。持ち金0で即敗北する条件と固定ベット額は、このゲーム独自の設定です。

ルール参照:

- [PokerStars: Texas Hold'em Rules](https://www.pokerstars.com/poker/games/texas-holdem/)
- [PokerStars: Poker Rules](https://www.pokerstars.com/poker/games/rules/)
- [WSOP: Official Tournament Rules](https://assets.wsopcdn.com/wsop/pdfs/2025-WSOP-Tournament-Rules.pdf)

## 使用ライブラリ・素材

- [Ebiten](https://github.com/hajimehoshi/ebiten) — ゲーム描画・入力
- [pgfsm](https://github.com/PenguinCabinet/pgfsm) — タイトル、ゲーム、結果画面の状態遷移
- [playing-cards-images](https://github.com/PenguinCabinet/playing-cards-images) — サブモジュールから52枚の表面画像と `card_back.png` を使用
- M+ 1p font — Ebiten のサンプルリソースに含まれる日本語フォント
