# Google Meeting クローン（MVP）要件定義

## 1. 目的・概要

個人開発として Google Meet 風の Web ミーティングアプリを構築する。
予約作成・招待リンク共有・ミーティング参加・映像/音声/画面共有・ホスト管理・退出後画面までを最小機能として提供する。

### スコープの特徴

* 認証なし（Googleアカウント認証は **MVP対象外**）
* 参加は URL のみ（コード参加なし）
* 予約ミーティングのみ（即時開始なし）
* 通話は LiveKit を用いる（音声/映像/画面共有）
* ホスト権限は hostToken により付与（作成者のみ所持）

---

## 2. 想定ユーザー・利用シナリオ

### 想定ユーザー

* 招待リンクを共有して少人数（最大10人）で短時間ミーティングを行うユーザー

### 代表シナリオ

1. ユーザーがミーティングを予約作成
2. 参加URLをコピーして共有
3. 参加者が URL を開く → プレビューでデバイス設定 → 参加
4. ルーム内で会話（音声/映像）＋必要に応じて画面共有
5. ホストが参加者を管理（ミュート/退出/全員退出）
6. 退出後画面から再参加 or ホームへ

---

## 3. 対象プラットフォーム・技術スタック

* クライアント: Web（Svelte）
* 通話基盤: LiveKit（SFU）
* バックエンド: Go（主） + Python（将来的に AI Agents 用に併用可能）
* インフラ: GCP + Kubernetes
* 録画: なし（MVP対象外）

---

## 4. 機能要件（MVP）

### 4.1 ミーティング予約作成

* 予約作成画面からミーティングを作成できる
* 入力項目

  * タイトル（任意）
  * 開始日時（必須）
  * 終了日時（必須）または所要時間（必須）
  * タイムゾーン（既定: Asia/Tokyo）
* 作成後に以下を表示

  * 参加URL（コピー可能）
  * hostToken（**このタイミングで一度だけ表示**）

#### 参加可能期間（時間制約）

* 開始時刻の **10分前から** 入室可能
* 終了時刻の **30分後まで** 入室可能
* 期間外アクセスは「開始前/終了済み」などの案内画面を表示

---

### 4.2 参加（URLのみ）

* URL形式: `/m/{meetingId}`
* 参加時の表示名

  * 任意入力（未入力の場合は `Guest-xxxx` を採用）
* 参加前プレビュー画面を必ず経由

  * カメラ映像プレビュー
  * マイク入力レベル（簡易）
  * デバイス選択（カメラ/マイク/スピーカー）
  * 参加ボタン
  * マイクOFF/カメラOFFを事前設定

---

### 4.3 ミーティングルーム（通話）

* 音声・映像・画面共有が利用できる（LiveKit）
* ルーム画面の必須 UI

  * 参加者の映像タイル表示
  * 自分の映像（プレビュー兼）
  * 操作ボタン

    * マイクON/OFF
    * カメラON/OFF
    * 画面共有開始/停止
    * 退出
  * 参加者一覧（名前/状態）

#### 画面共有（要件確定）

* **誰でも画面共有できる（ホスト制限なし）**
* 同時に複数共有を許すかはMVPでは実装都合で決める

  * 推奨: 同時共有は1つまで（新規共有時は切替）

---

### 4.4 ホスト機能（強い管理）

ホストは以下の管理操作ができる。

* 参加者のミュート（強制ミュート要求）
* 参加者を退出させる（kick）
* ルーム終了（全員退出）

#### ホスト権限付与方式（要件確定）

* ミーティング作成時に発行される **hostToken** を保持しているユーザーのみホストになれる
* hostToken は参加URLには含めない
* hostToken は **サーバーに平文保存しない**（ハッシュ保存）

---

### 4.5 退出・退出後画面

* 退出操作で通話から離脱できる
* 退出後画面で以下を提供

  * 再参加（同じURLへ）
  * ホームへ

---

## 5. 画面要件（ページ一覧）

1. ホーム

* 「ミーティングを予約」

2. 予約作成

* 入力フォーム（タイトル、開始、終了）
* 作成結果（参加URL、hostToken）

3. 参加前プレビュー（/m/{meetingId}）

* デバイス設定
* 表示名入力（任意）
* 参加

4. ミーティングルーム

* 映像タイル/参加者一覧/コントロール
* ホスト操作 UI（ホストの場合のみ）

5. 退出後画面

* 再参加/ホーム

---

## 6. API要件（バックエンド責務）

バックエンドは「予約管理」と「LiveKit token 発行」と「ホスト操作」を提供する。

### 6.1 API一覧（MVP）

* `POST /api/meetings`

  * req: `{ title?: string, startsAt: string, endsAt: string }`
  * resp: `{ meetingId: string, joinUrl: string, hostToken: string }`
  * 備考: hostTokenはこのレスポンスでのみ返す（再取得不可）

* `GET /api/meetings/{meetingId}`

  * resp: `{ meetingId, title, startsAt, endsAt, status }`
  * status例: `scheduled | joinable | ended`

* `POST /api/meetings/{meetingId}/join`

  * req: `{ displayName?: string, hostToken?: string }`
  * resp: `{ livekitToken: string, role: "host" | "participant" }`
  * join可能期間外の場合は 4xx を返す

* `POST /api/meetings/{meetingId}/host/mute`

  * req: `{ identity: string, muted: true }`
  * auth: hostToken（例: `Authorization: Bearer <hostToken>`）
  * resp: `200`

* `POST /api/meetings/{meetingId}/host/kick`

  * req: `{ identity: string }`
  * auth: hostToken
  * resp: `200`

* `POST /api/meetings/{meetingId}/host/end`

  * auth: hostToken
  * resp: `200`

---

## 7. データ要件（最小データモデル）

### meetings

* `id` (UUID)
* `title` (nullable)
* `starts_at` (timestamp)
* `ends_at` (timestamp)
* `created_at` (timestamp)
* `host_token_hash` (string)
* `settings_json` (json, optional)

### participants（任意：ログ・分析用途。MVPでは省略可）

* `id`
* `meeting_id`
* `identity`（LiveKit identity）
* `display_name`
* `role`
* `joined_at`
* `left_at`

---

## 8. 非機能要件

* 想定規模: 1部屋、最大10人
* 可用性: 個人開発レベル（SLOは厳密に置かない）
* セキュリティ（MVPの最低ライン）

  * hostToken 平文保存しない（ハッシュ化）
  * hostToken をURLに含めない
  * join API で hostToken を渡したときのみホスト扱い
* 監視/ログ

  * APIアクセスログ、エラーログ
  * （任意）参加/退出イベントログ

---

## 9. 受け入れ条件（Definition of Done）

* 予約を作成し、参加URLを別ブラウザで開いて参加できる
* 2〜3人で音声・映像が相互に見える/聞こえる
* 画面共有ができ、他参加者が視聴できる
* ホストが参加者をミュート/退出できる
* ホストが全員退出でルームを終了できる
* 退出後画面から再参加/ホームへ遷移できる

---

## 10. 今後の拡張候補（Phase2）

* Googleログイン（OAuth）と招待制御（招待された人のみ）
* 待機室（承認制）
* チャット
* 録画
* カレンダー連携
* AI Agents（議事録、要約、アクション抽出、次回予定提案）