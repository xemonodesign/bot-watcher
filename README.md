# Discord Server Count Monitor Bot

指定したDiscord botのサーバー数を毎日定時に確認し、Discord上で通知するGoで書かれたbotです。

## 機能

- 指定したDiscord botのサーバー数を取得
- 毎日指定した時刻に自動通知
- 複数のAPIソースからの取得に対応（top.gg、Discord Bot List）
- エラー時の通知機能
- **[NEW]** API使用回数の計測機能
- **[NEW]** 知性アンケート（静的サイトのフォーム）受信 → Discord通知機能
- **[NEW]** Jicoo Webhook → Discord通知機能

## セットアップ

### 1. 依存関係のインストール

```bash
go mod download
```

### 2. 環境変数の設定

`.env.example`を`.env`にコピーして、必要な情報を入力します：

```bash
cp .env.example .env
```

以下の環境変数を設定してください：

- `DISCORD_TOKEN`: 監視用botのトークン（必須）
- `CHANNEL_ID`: 通知を送信するチャンネルのID（必須）
- `TARGET_BOT_IDS`: 監視対象のbotのID（必須、カンマ区切りで複数指定可能）
- `TOPGG_TOKEN`: top.gg APIトークン（オプション）
- `BOT_TOKENS`: bot未登録サイトのボット用トークン（オプション、形式: BOT_ID:TOKEN）
- `CUSTOM_WEBHOOKS`: カスタム統計エンドポイント（オプション、形式: BOT_ID:URL）
- `NOTIFICATION_TIME`: 通知時刻（デフォルト: 09:00）
- `PORT`: HTTPサーバーのポート（デフォルト: 8080）
- `TIMEZONE`: 定時処理のタイムゾーン（IANA名、デフォルト: Asia/Tokyo）
- `DISCORD_WEBHOOK_URL`: Jicoo通知用のDiscord Incoming Webhook URL（推奨）
- `JICOO_WEBHOOK_SECRET`: Jicoo Webhook署名シークレット（推奨）

### 3. Discord Botの作成

1. [Discord Developer Portal](https://discord.com/developers/applications)にアクセス
2. "New Application"をクリックしてアプリケーションを作成
3. "Bot"セクションに移動し、botを作成
4. トークンをコピーして`.env`の`DISCORD_TOKEN`に設定
5. botを通知したいサーバーに招待

### 4. top.gg APIトークンの取得（推奨）

正確なサーバー数を取得するために：

1. [top.gg](https://top.gg)にアクセス
2. 監視対象のbotページに移動
3. "Webhooks"セクションでAPIトークンを取得
4. `.env`の`TOPGG_TOKEN`に設定

## 実行

```bash
go run main.go
```

または、ビルドしてから実行：

```bash
go build -o statbot
./statbot
```

## Docker対応（オプション）

Dockerfileを作成して実行することも可能です：

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o statbot

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/statbot .
CMD ["./statbot"]
```

## 通知時刻の設定

`NOTIFICATION_TIME`は以下の形式で設定できます：

- `HH:MM`形式（例: `09:00`、`15:30`）
- Cron形式（例: `0 9 * * *`で毎日9時0分）

## Bot Listに登録されていないbotの監視方法

### 方法1: Botトークンを使用（最も正確）

監視したいbotのトークンがある場合、直接Discord APIを使用してサーバー数を取得できます：

```bash
# .envファイルに追加
BOT_TOKENS=123456789012345678:MTA2NzQ...,987654321098765432:MTI3ODk...
```

**shardされたbotについて：**
- Gateway接続を使用して正確なサーバー数を取得
- REST APIとGateway APIの両方を試行し、より大きい値を採用
- shardされたbotでも正確な総サーバー数を取得可能

### 方法2: カスタムWebhookエンドポイント

botが独自の統計APIを提供している場合：

```bash
# .envファイルに追加
CUSTOM_WEBHOOKS=123456789012345678:https://api.mybot.com/stats
```

Webhookは以下のようなJSONを返す必要があります：
```json
{
  "server_count": 1234  // または "guilds", "serverCount" など
}
```

### 方法3: 相互サーバーのみ（制限あり）

上記の方法が使用できない場合、監視botと同じサーバーにいるbotのみカウントされます（完全な数値ではありません）。

## トラブルシューティング

### サーバー数が取得できない場合

1. Bot Listに登録されていないbotの場合：
   - `BOT_TOKENS`にbotのトークンを設定
   - または`CUSTOM_WEBHOOKS`にカスタムエンドポイントを設定
2. `TOPGG_TOKEN`が正しく設定されているか確認
3. APIトークンの権限を確認

### 通知が送信されない場合

1. `CHANNEL_ID`が正しいか確認
2. botがそのチャンネルへのメッセージ送信権限を持っているか確認
3. ログでエラーメッセージを確認

## 追加機能 API & Webhooks

本botはHTTPサーバーとしても動作します。

### 1. API使用回数計測 (`/api/count`)

指定したラベルのAPI呼び出し回数を計測し、毎日09:00にDiscord Webhookへ通知します。

- **URL**: `/api/count?label=YOUR_LABEL`
- **Method**: GET / POST（`OPTIONS` はプリフライト用でカウントされません）
- **仕様**:
  - ラベルごとにカウント（ラベルは64文字まで）
  - 毎日00:00（`TIMEZONE`、既定は Asia/Tokyo）にその日の集計を締める
  - 毎日09:00に **前日分** を `CHANNEL_ID` へ送信（ラベルはアルファベット順、0件なら「記録なし」）
  - `Access-Control-Allow-Origin: *` を返すのでブラウザから直接叩けます
  - カウンターはメモリ上にあるため、再起動すると当日分は失われます

#### Webサイトの訪問数を数える

静的サイト（GitHub Pages など）の `</body>` 直前に以下を入れると、タブごとに1回だけカウントされます：

```html
<script>
(() => {
  try {
    if (sessionStorage.getItem("xv")) return;
    sessionStorage.setItem("xv", "1");
  } catch (_) {}
  fetch("https://YOUR_HOST/api/count?label=YOUR_LABEL",
        { mode: "no-cors", keepalive: true }).catch(() => {});
})();
</script>
```

### サーバー数の公開 (`/api/servers`)

毎日の通知のために取っているサーバー数を、静的サイト（知性・はいロボ・かしこ研）が読めるように返します。

- **URL**: `/api/servers`
- **Method**: GET（`OPTIONS` はプリフライト用）
- **返すもの**: bot の ID をキーにした JSON

```json
{ "864802145487814656": { "name": "…", "servers": 10000, "updated_at": "2026-12-13T00:00:00Z" } }
```

- **仕様**:
  - `servers` は有効数字2桁に**切り下げた**数（10234 → 10000、5678 → 5600）。正確な数は外に出しません
  - 起動時と毎日の通知（`NOTIFICATION_TIME`）のときに取った値を覚えておいて返すだけ。ページが開かれても Discord には聞きに行きません
  - 取れなかった bot は前の値のまま。1度も取れていない bot は載りません（起動直後は `{}`）
  - `Access-Control-Allow-Origin: *`、`Cache-Control: public, max-age=600`
  - 外から読めるようにするには、トンネル（cloudflared の config）の公開パスに `/api/servers` を足す必要があります

### 2. アンケートフォーム受信 (`/api/survey`)

静的サイト（chisei_web の `/thankyou`、xemono.life の `/minirobo/thankyou-*` と `/hibot/thankyou`）に置いた素HTMLの `<form>` から直接送られてくるアンケートを受け取り、Botが `CHANNEL_ID` へ転送します。Framerのフォーム機能やWebhookは経由しません。

- **URL**: `/api/survey`
- **Method**: POST（`OPTIONS` はプリフライト用）
- **受け付ける形式**: `application/x-www-form-urlencoded`、`multipart/form-data`、JSON（`application/json` / `text/plain`）
- **仕様**:
  - `Access-Control-Allow-Origin: *` を返すのでブラウザの `fetch()` から直接送れる（form-urlencoded ならプリフライトも不要）
  - フィールドは送られてきた順のまま、`**設問名**` + 引用ブロックの形でDiscordに投稿する
  - 空欄の設問は飛ばす。全部空なら 400
  - ハニーポット `website` が埋まっていたら捨てる（botに悟られないよう 200 を返す）
  - `_next` フィールドがあり、JS無しの `<form>` 送信（ナビゲーション）なら、送信後に `Referer` と同じホスト上の `_next` へ 303 リダイレクトする（別ホストへは飛ばさない）。`fetch()` からの送信には `{"ok":true}` を返す
  - 本文は 64KB まで、1回答は 1500 文字で切り詰め、Discordの 2000 文字制限内に収める
  - `_product` フィールドがあれば見出しを「📨 **<_product>のアンケートが届きました**」にする（無ければ従来どおり「知性アンケートが届きました」）
  - `_page` フィールドに http(s) の URL があれば、末尾に送信元ページとして小さく添える（URL 以外は無視）
  - `_next` / `_product` / `_page` / `website` は設問として扱わない

#### サイト側の最小例

```html
<form method="post" action="https://YOUR_HOST/api/survey" accept-charset="UTF-8">
  <label>知性をどこで知りましたか？<textarea name="知性をどこで知りましたか？"></textarea></label>
  <input type="hidden" name="_next" value="/thankyou/#survey-sent">
  <label hidden aria-hidden="true">website<input type="text" name="website" tabindex="-1" autocomplete="off"></label>
  <button type="submit">送信</button>
</form>
```

xemono.life のサンクスページは、質問文をフィールド名にして `_product`（例: `ねおきゴーレム`）と `_page`（ページの URL）を添え、`fetch()` で form-urlencoded を送っています。

`/api/framer` は以前のFramer Webhook用エンドポイントで、互換のために残しています（受け取ったJSONをそのまま転送するだけ）。

### 3. Jicoo Webhook転送 (`/api/jicoo`)

[Jicoo Webhook](https://developer.jicoo.com/doc-355758) を受け取り、Discord Incoming Webhookへ通知します。

- **URL**: `/api/jicoo`
- **Method**: POST
- **仕様**:
  - 受信後にHTTP 200を返却（Jicooの再送条件に対応）
  - `JICOO_WEBHOOK_SECRET` 設定時は `Jicoo-Webhook-Signature` をHMAC-SHA256で検証
  - 予約作成・変更・キャンセル等のイベントを埋め込みメッセージに整形
  - `DISCORD_WEBHOOK_URL` へ送信（未設定時は `CHANNEL_ID` へBot送信）

#### Jicoo側の設定手順

1. [Jicoo Webhook設定](https://www.jicoo.com/dashboard/webhooks) でエンドポイントを作成
2. URLに `https://YOUR_HOST/api/jicoo` を指定
3. 表示される署名シークレットを `JICOO_WEBHOOK_SECRET` に設定
4. Discordチャンネルの Integrations → Webhooks で作成したURLを `DISCORD_WEBHOOK_URL` に設定

## ライセンス

MIT