# bedrock-training

API → Valkey → 低速な永続ストレージ、という階層型ストレージを自作して分散ストレージの基礎を学ぶためのリポジトリ。

名前は bedrock（岩盤）から。速いが揮発する層の下にある、動かない永続層を指す。

```
client ──► API ──► Valkey ──► Store
                    hot        cold
                    fast       slow
                    volatile   persistent
```

## 目的

「速いが揮発する層」と「遅いが永続する層」の間に何を置き、どこで何が失われるかを、実装と障害注入で確かめる。

## 開発方針

- コーディング自体は AI を利用する
- 実装方針が見えていても一気に実装しない。一気に実装すると、動きの理解は結局段階的になってしまうため
- テストなどの設計過程を通して、動きを理解する

## 実験項目

| テーマ | 見るもの |
| --- | --- |
| write-through / write-behind | 故障時に失われる書き込みの範囲 |
| cache-aside / read-through | ヒット率、整合性、cache stampede |
| TTL / eviction | キャッシュからの追い出しと永続層の乖離 |
| 背圧 / バッチ flush | Valkey への流入が Store の書き込み速度を超えたときの振る舞い |
| 遅延・停止注入 | Valkey 停止、Store 遅延時の API の応答 |
| 復旧 | Valkey を消して再起動した後、何が残り、何を再構築するか |

## 構成（案）

| 層 | 候補 |
| --- | --- |
| API | Go |
| Cache | Valkey |
| Store | ファイル / SQLite / PostgreSQL（遅延を注入） |

`docker compose` で一式を起動できる形から始める。

## 進め方

1. API から Store へ直接読み書きできる最小構成を作る
2. 間に Valkey を挟み、まず素朴な write-through を実装する
3. 遅延・停止を注入し、どこで何が失われるかを記録する
4. write-behind / バッチ flush / 背圧を足し、損失の境界を明示する

## 動かす

valkey を Docker で起動:

```sh
docker compose up -d valkey
```

API はバイナリで起動:

```sh
make build
./bin/bedrock-training
curl -s localhost:8080/health
```
