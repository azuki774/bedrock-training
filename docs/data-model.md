# データモデル

store が扱うデータは1種類だけ。

## レコード

```go
type KV struct {
    Key   string // ソート可能な bytes の可読な view
    Value []byte // 不透明。store は中身を解釈しない
}
```

| 項目 | 仕様 |
| --- | --- |
| key | 空不可。バイト順でソート。同一 key への PUT は上書き |
| value | 任意のバイト列。空も可（不在とは区別する） |
| サイズ上限 | key 1 KiB / value 1 MiB（暫定） |
| version / expiry | value の外のメタデータ。API の戻り値には出さない |

## key のエンコード

```text
namespace/segment/segment/...
```

- 区切りは `/`
- 数値セグメントは固定幅でゼロ埋めする。バイト順 = 数値順
  - epoch 秒: `%010d`
  - 連番 ID: `%020d`
- 区切り文字を含む値はエスケープする（`%2F` など）。長さプレフィックス方式でもよい

例:

```text
m/room.temperature/room=bedroom/1796513400   → 21.4
s/session/8f3a...                            → {"user":"alice","expires":...}
ledger/2026-12/0001                          → {"date":"...","category":"食費","amount":1280}
```

## なぜ bytes か

- value に型を持たせると document store になる。型は codec 層（StringCodec / Int64Codec / JSONCodec）に置く
- int key は複合キーを表現できず、符号・幅・エンディアンの問題だけ持ち込む
- etcd / RocksDB も byte key、Redis も binary-safe な string key

## key の生成

キーの組み立ては helper に閉じ込め、呼び出し側で文字列連結しない:

```go
func MetricKey(name string, labels map[string]string, ts time.Time) string
func SessionKey(id string) string
```

`/` のエスケープとゼロ埋めは helper の責任。
