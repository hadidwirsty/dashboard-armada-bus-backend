# Dashboard Armada Bus — Backend

Latihan backend Go tahap awal dengan pemeriksaan kesehatan layanan. Penyimpanan riwayat di PostgreSQL dan pemberitahuan saat bus memasuki area depot masih dirancang.

## Prasyarat

- Go 1.27.5+

## Menjalankan Server

```sh
go run ./cmd/server
```

Server berjalan di `:8080`.

## Endpoint yang Tersedia Saat Ini

### `GET /health`

Memeriksa kesiapan layanan HTTP.

- **200 OK** (`Content-Type: application/json`):
  ```json
  {"status":"ok"}
  ```
- **405 Method Not Allowed** jika diakses selain `GET`.

Contoh verifikasi:

```sh
curl -i http://localhost:8080/health
```

## Pengujian & Verifikasi

```sh
gofmt -l .
go vet ./...
go test -v ./...
```
