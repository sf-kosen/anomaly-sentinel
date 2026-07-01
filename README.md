# Anomaly Sentinel

Anomaly Sentinel は、Discord サーバー内のスパム、乗っ取り投稿、画像や URL のばらまき、複数チャンネル横断投稿を検出するための軽量 Anti-Spam Bot です。

このリポジトリは、まず MVP の Step 1〜3 として、Discord Gateway 接続、メッセージ監視、SQLite 永続化、メッセージ特徴量抽出、ユーザー行動プロファイルの基盤までを実装しています。

## 目的

従来の固定ルール型スパム対策だけでは、サーバーごとの通常行動や、乗っ取られた一般ユーザーの異常投稿を扱いづらい場合があります。

Anomaly Sentinel は、将来的に軽量なオンライン学習モデルを使い、サーバーごとの普段の投稿傾向から外れたメッセージを検出することを目指します。

設計上の基本方針は次の通りです。

- 怪しい投稿は早めに検知する
- 投稿の検疫は復元可能な運用にする
- ユーザー制限は慎重に行う
- AI スコアだけで強い処分をしない
- 同じ画像、URL、文面などの素材拡散を重視する
- Mod のフィードバックでサーバーごとに適応する
- 本文全文や画像本体は原則保存しない
- VPS 上で軽量に常駐できる構成にする

## 現在の実装範囲

現在は Step 1〜3 までの基盤実装です。

実装済み:

- Go プロジェクト構成
- `discordgo` による Discord Gateway 接続
- `MESSAGE_CREATE` イベント監視
- SQLite WAL mode の初期化
- 仕様書に沿った主要テーブルの migration
- メッセージから `MessageVector` を抽出
- URL 抽出と domain 正規化
- Discord invite の検出
- 本文正規化と SimHash
- 添付ファイル metadata ベースの fingerprint
- `recent_events` への短期履歴保存
- 直近 5 分 / 10 分の簡易集計
- `user_profiles` の作成と更新
- Behavior Profile の分類
- Tiny AI に渡すための `Features` 構築
- 実験用 TinyModel
- synthetic データによる AI 評価 CLI
- 基本ユニットテスト

未実装:

- Bot 本体への TinyModel 接続
- Mod feedback によるオンライン学習
- Decision Engine
- Strict Content Hold
- Hard Evidence Gate
- Message Quarantine
- Mod レビュー用ボタン
- Capability Restriction
- Slash Commands
- Incident 管理
- systemd unit

## 技術スタック

- 言語: Go
- Discord ライブラリ: `github.com/bwmarrin/discordgo`
- DB: SQLite
- SQLite driver: `modernc.org/sqlite`
- 起動方式: 単一バイナリ想定
- 外部 AI API: なし
- LLM 判定: なし

SQLite driver は pure Go の `modernc.org/sqlite` を使用しています。CGO を前提にしないため、単一バイナリ運用に寄せやすい構成です。

## Discord 側の要件

### Gateway Intents

Bot には以下の Intent が必要です。

- Guilds
- GuildMessages
- MessageContent
- GuildMembers

Developer Portal で `Message Content Intent` を有効化してください。

### Bot 権限

将来的な機能まで含めると、以下の権限を想定しています。

- View Channels
- Read Message History
- Send Messages
- Manage Messages
- Manage Roles
- Moderate Members
- Use Slash Commands

現在の Step 1〜3 実装では、主にメッセージ受信と監視が中心です。検疫、ロール付与、Timeout はまだ実行しません。

## セットアップ

### 1. 依存関係の取得

```powershell
go mod tidy
```

### 2. 環境変数の設定

`.env.example` を参考に設定してください。

```env
DISCORD_TOKEN=
DATABASE_PATH=./sentinel.db
DEFAULT_MODE=shadow
LOG_LEVEL=info
```

PowerShell で一時的に設定する例:

```powershell
$env:DISCORD_TOKEN="your bot token"
$env:DATABASE_PATH="./sentinel.db"
$env:DEFAULT_MODE="shadow"
$env:LOG_LEVEL="info"
```

### 3. 起動

```powershell
go run ./cmd/sentinel
```

起動に成功すると、Discord Gateway に接続し、受信したメッセージを JSON ログで出力します。

## 開発用コマンド

テスト:

```powershell
go test ./...
```

ビルド:

```powershell
go build ./cmd/sentinel
```

生成される実行ファイルは Windows では `sentinel.exe` になります。リポジトリには含めません。

### Tiny AI 実験

Bot 本体にはまだ AI 判定を接続していませんが、実験用 CLI で TinyModel の synthetic 評価を確認できます。

```powershell
go run ./cmd/ai-experiment
```

この CLI は、人工シナリオに対して以下を表示します。

- 学習前後の spam quarantine rate
- 通常投稿の quarantine false positive rate
- 通常投稿の restrict false positive rate
- シナリオ別 score
- 上位理由

現時点の Tiny AI は実験用です。Discord 上の削除、検疫、ロール付与、Timeout には接続していません。

#### 2026-07-01 時点の synthetic 実験結果

以下は `go run ./cmd/ai-experiment` を実行した結果の要約です。すべて人工的に作ったダミーデータでの評価であり、実サーバーの精度を保証するものではありません。

評価に使った主なデータ:

- `base`: 手作りの基本 synthetic シナリオ
- `perturbed holdout`: base に揺らぎを加えた未学習データ
- `ambiguous cases`: 正常とスパムが近い境界ケース
- `normal stress holdout`: 盛り上がり時や正規告知など、誤検知しやすい正常投稿のみ
- `8% label noise`: Mod feedback のミスを想定して 8% のラベルを反転した学習データ

主要結果:

```text
seeded / perturbed holdout:
  spam quarantine rate: 54.6% (225/412)
  normal quarantine false positive: 0.0% (0/426)
  quarantine accuracy: 77.7%

trained / perturbed holdout:
  spam quarantine rate: 100.0% (412/412)
  normal quarantine false positive: 0.0% (0/426)
  quarantine accuracy: 100.0%

trained with 8% label noise / perturbed holdout:
  spam quarantine rate: 97.8% (403/412)
  normal quarantine false positive: 0.0% (0/426)
  quarantine accuracy: 98.9%

trained / ambiguous cases:
  spam quarantine rate: 66.7% (2/3)
  normal quarantine false positive: 0.0% (0/3)
  quarantine accuracy: 83.3%

trained / normal stress holdout:
  normal review false positive: 7.4% (40/540)
  normal quarantine false positive: 0.0% (0/540)
  normal restrict false positive: 0.0% (0/540)
```

簡易ルールベースとの比較:

```text
rule baseline / perturbed holdout:
  spam quarantine rate: 32.8% (135/412)
  normal quarantine false positive: 0.0% (0/426)
  quarantine accuracy: 66.9%

rule baseline / ambiguous cases:
  spam quarantine rate: 0.0% (0/3)
  normal quarantine false positive: 0.0% (0/3)
  quarantine accuracy: 50.0%
```

学習回数別の傾向:

```text
clean training:
  epoch 0:   holdout hit 54.6%, stress quarantine FP 0.0%
  epoch 3:   holdout hit 99.5%, stress quarantine FP 30.6%
  epoch 10:  holdout hit 99.8%, stress quarantine FP 3.5%
  epoch 18:  holdout hit 100.0%, stress quarantine FP 0.0%
  epoch 40:  holdout hit 100.0%, stress quarantine FP 0.0%

noisy training, 8% flipped labels:
  epoch 18:  holdout hit 97.8%, stress quarantine FP 0.0%
  epoch 40:  holdout hit 98.1%, stress quarantine FP 0.0%
  epoch 160: holdout hit 96.6%, stress quarantine FP 0.0%
  epoch 320: holdout hit 94.9%, stress quarantine FP 0.0%
```

見えている弱点:

- 短い学習では、正常な盛り上がり投稿を強く疑いやすい
- ラベルノイズがある状態で学習しすぎると、holdout の検出率が下がる
- `spam_image_before_spread` は `score=0.023` で見逃しており、拡散前の画像スパム検知は弱い
- `normal_incident_resource_link_wave` は最大 `score=0.798` まで上がり、review には乗るが quarantine には届かなかった

現時点の判断:

- Tiny AI は補助スコアとしては有望
- AI スコア単体で削除、Timeout、ロール制限はしない
- quarantine は AI 高スコアに加えて Hard Evidence Gate を必須にする
- 画像スパムは AI ではなく、同一 fingerprint の拡散検知を主役にする
- 初期運用では Shadow mode でスコア分布を見てから Safe mode に移行する

## データ保存方針

この Bot は、プライバシーと軽量運用を重視します。

現在の実装では、メッセージ本文全文や添付 URL 全文は長期保存しません。保存する主な情報は、以下のような軽量な特徴量と hash です。

- guild ID
- channel ID
- user ID
- message ID
- content fingerprint
- domain hash
- 添付 metadata 由来の fingerprint
- メッセージの有無、URL の有無、mention 数などの集計情報

添付画像本体の保存や pHash 計算は MVP では行いません。

## ディレクトリ構成

```text
cmd/sentinel/
  main.go

cmd/ai-experiment/
  main.go

internal/config/
  config.go

internal/discord/
  bot.go
  handlers.go
  commands.go
  components.go

internal/features/
  vector.go
  extractor.go
  normalizer.go
  fingerprint.go
  simhash.go
  features.go

internal/model/
  tiny_model.go
  explanation.go
  experiment.go

internal/profile/
  profile.go
  topk.go
  ewma.go

internal/store/
  sqlite.go
  migrations.go
  models.go

internal/testdata/
  synthetic.go
```

## 実装メモ

### MessageVector

Discord の `MESSAGE_CREATE` から、本文、添付、URL、mention、everyone mention などを抽出します。

本文は正規化したうえで SimHash に変換し、本文全文は保存しません。

### Attachment Fingerprint

添付ファイルは、画像本体ではなく metadata から fingerprint を作ります。

使用する値:

- filename
- content_type
- size
- width
- height

### Domain Hash

URL は domain のみを抽出し、hash 化します。

例:

```text
https://example.com/a/b -> example.com
```

### UserProfile

通常投稿からユーザーごとの行動傾向を更新します。

保持する主な値:

- message_count
- image_rate
- url_rate
- mention_rate
- cross_channel_rate
- usual_channels_json
- usual_domains_json
- trust_score

### Behavior Profile

現時点では、軽量なルールで以下に分類します。

- `newcomer`
- `regular`
- `media_creator`
- `announcer`
- `tech_url`

この分類は保護属性ではなく、投稿行動の傾向を表すためのものです。

## 今後の実装予定

次の実装単位は、実験用 TinyModel を Bot 本体に接続する Step 4〜5 が自然です。

Step 4:

- guild ごとの TinyModel 読み込み
- `models` テーブルへの weight / bias 保存
- MESSAGE_CREATE から AI score を算出
- AI score と上位理由を構造化ログに出力
- まだ Discord 上の削除や制限には接続しない

Step 5:

- Decision Engine
- Profile 別 threshold
- Strict Content Hold
- Hard Evidence Gate
- Shadow / Safe / Aggressive mode の action 分岐
- AI score 単体ではなく Hard Evidence と組み合わせて quarantine 判定

その後、Step 6 以降で検疫チャンネル、Mod ボタン、feedback 学習、制限ロール、Slash Commands を実装します。

## 運用方針

本 Bot は「即処罰する Bot」ではなく、「怪しい投稿を検疫し、必要な場合だけ短時間の能力制限を行う Bot」として設計します。

特に重要な原則:

```text
過剰に疑ってもよい。
ただし、過剰に処分してはいけない。
```

導入時は必ず Shadow mode から開始し、サーバー内の通常投稿傾向を確認してから Safe mode に切り替える想定です。

## ライセンス

現時点では未設定です。運用方針に合わせて後で追加してください。
