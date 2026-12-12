# smart貸出

社内やサークルの備品の予約・貸出を管理するWebアプリです。

## 使用技術
Go / Gin / GORM / PostgreSQL / Bootstrap

## 起動方法
Go と Docker Desktop が必要です。

    docker compose up -d
    go mod tidy
    go run .

ブラウザで http://localhost:8080 を開きます。
