# go-playground

Go temellerini pekiştirmek için yazılmış mini programlar. Ana proje: [nsosyal-core](https://github.com/emirrfurkan/nsosyal-core).

| Klasör | Konu | Çalıştır |
|---|---|---|
| [`todo/`](todo) | struct + slice + map, JSON kalıcılık, CLI | `go run ./todo add "Süt al"` / `list` / `done 1` / `remove 1` |
| [`shapes/`](shapes) | interface, polimorfizm | `go run ./shapes` |
| [`errwrap/`](errwrap) | `%w`, `errors.Is`, `errors.As`, özel hata tipi | `go run ./errwrap config.txt` |
| [`parallelget/`](parallelget) | goroutine, `sync.WaitGroup`, `context` timeout | `go run ./parallelget` |
| [`workerpool/`](workerpool) | channel, worker pool (3 worker / 20 iş) | `go run ./workerpool` |

## Test

Her program table-driven testlerle gelir:

```bash
go test ./...
go test -race ./...
```

## Öğrendiklerim

- **Map sırasızdır**: sıralı çıktı için slice'a kopyalayıp `sort.Slice` kullanılır.
- **Interface'ler örtük uygulanır**: `implements` yok; metotları olan her tip arayüzü sağlar.
- **Hata sarmalama**: `fmt.Errorf("...: %w", err)` bağlam ekler; `errors.Is` zincirde değer, `errors.As` zincirde tip arar.
- **WaitGroup**: `Add` goroutine başlamadan önce çağrılır; her goroutine kendi slice indeksine yazarsa kilit gerekmez.
- **Worker pool**: `jobs` kanalı kapanınca `range` biter; tüm worker'lar bitince `results` ayrı bir goroutine'de kapatılır.
