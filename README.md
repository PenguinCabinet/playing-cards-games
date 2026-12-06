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
- 対戦中: `R` で新しいゲーム／大会に参加（ホールデムは参加料を再度支払い）、`Esc` でタイトルに戻る
- 結果画面: `Enter` / `Space` または「もう一度遊ぶ」で再戦
- 結果画面: `Esc` / `T` または「タイトル画面に戻る」でタイトルへ戻る

神経衰弱は8組のペアを取り合います。テキサスホールデムはブラインド、プリフロップからリバーまでのベッティング、フォールド、ショーダウンに対応しています。ベット／レイズは現在のビッグブラインドの2倍刻みで、5ハンドごとにブラインドが上がります。複数ハンドを続け、どちらかの持ち金が0になった時点で勝敗が決まります。

### ヘッズアップ大会の初期設定

- 所持金: 1人 `$100.00`
- 参加料: 1人 `$5.50`（賞金分 `$5.00` + 手数料 `$0.50`）
- 初期スタック: 1人 1,500チップ
- 初期ブラインド: スモール `$10` / ビッグ `$20`
- ブラインド: 5ハンドごとに段階的に上昇
- 参加料から集まる賞金プール: `$10.00`（勝者が獲得）

参加料やスタックには世界共通の固定値がないため、一般的なヘッズアップSNGの例をもとにしたゲーム内設定です。持ち金が参加料未満になると再参加できません。

ルール参照:

- [PokerStars: Texas Hold'em Rules](https://www.pokerstars.com/poker/games/texas-holdem/)
- [PokerStars: Poker Rules](https://www.pokerstars.com/poker/games/rules/)
- [PokerCoach: Sit & Go Poker](https://pokercoacho.com/sit-and-go-poker) — 1,500チップ、10/20ブラインドの一般例
- [PokerStars: Tournament Structure](https://www.pokerstars.com/poker/learn/strategies/understanding-structure-in-tournament-poker/) — 参加料とスタックは大会ごとに異なる
- [WSOP: Official Tournament Rules](https://assets.wsopcdn.com/wsop/pdfs/2025-WSOP-Tournament-Rules.pdf)

## 使用ライブラリ・素材

- [Ebiten](https://github.com/hajimehoshi/ebiten) — ゲーム描画・入力
- [pgfsm](https://github.com/PenguinCabinet/pgfsm) — タイトル、ゲーム、結果画面の状態遷移
- [playing-cards-images](https://github.com/PenguinCabinet/playing-cards-images) — サブモジュールから52枚の表面画像と `card_back.png` を使用
- M+ 1p font — Ebiten のサンプルリソースに含まれる日本語フォント
