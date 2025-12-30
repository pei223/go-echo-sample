# Go Echo Sample Application
Go Echo FWを使用したユーザーCRUDサンプルアプリケーション.

FWキャッチアップを目的としているため、いくつか妥協点はあり。
- JWTなど認証はFWキャッチアップ対象外
- websocketなどの特定機能は必要になったら個別でやればいいから対象外
- 色々modelに詰め込んでいて構造が微妙
- validationのエラー構造が雑すぎる
- テストがない
  - 一般的なgomockとかで作るだけだからFWと関係ない

## 機能
- ユーザーのCRUD操作（作成、読み取り、更新、削除）
- トランザクション管理（更新操作での使用例）
- 構造化ロギング（log/slog）
- バリデーション（go-playground/validator）
- ミドルウェア
  - Logger（リクエストログ）
  - CORS
  - Request ID（リクエストごとのユニークID）
  - Recover（パニックからの回復）
- カスタムエラーハンドラー
- GORM + MySQL

## セットアップ
```bash
source .env.example 
```

```bash
# MySQL コンテナを起動
docker run -d \
  --name go-echo-sample-mysql \
  -e MYSQL_ROOT_PASSWORD=password \
  -e MYSQL_DATABASE=go_echo_sample \
  -p 3306:3306 \
  mysql:8.0

# 起動確認
docker ps

# ログ確認
docker logs go-echo-sample-mysql
```

```bash
go mod download
```

```bash
go run cmd/server/main.go
```

サーバーは `http://localhost:8080` で起動します。

```bash
# コンテナ停止
docker stop go-echo-sample-mysql

# コンテナ削除
docker rm go-echo-sample-mysql

# コンテナ停止 & 削除
docker rm -f go-echo-sample-mysql

# ログ確認
docker logs -f go-echo-sample-mysql

# MySQL に接続
docker exec -it go-echo-sample-mysql mysql -uroot -ppassword go_echo_sample

# コンテナ一覧確認
docker ps
```
