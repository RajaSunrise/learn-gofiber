# Panduan Lengkap Belajar Go Fiber v3 🚀

Ini adalah folder khusus untuk mempelajari **Go Fiber versi 3**.

Versi terbaru ini membawa sejumlah peningkatan performa, perbaikan bug, dan perubahan API yang sangat penting dibandingkan dengan Fiber v2 (seperti dihilangkannya konfigurasi `Prefork` dari `fiber.Config` ke `app.Listen()`).

## Daftar Isi Contoh

Semua file yang sama dari versi 2 telah diimpor ke sini dengan perbaikan import path ke `github.com/gofiber/fiber/v3`:

*   **Pembuatan Aplikasi:** `01_app_creation_example.go`, `01_websocket_...`
*   **Routing:** `02_routing_...go` (Basic, Groups, Naming, Optional Wildcard, Parameters, List Routes, SSE)
*   **Middleware:** `03_middleware_...go` (Builtin, Custom, Scope)
*   **Context & Response:** `04_context_...go`, `06_response_...go`
*   **Request & Body Parsing:** `05_request_...go`
*   **CRUD Example:** `07_crud_example.go`
*   **Penanganan Error:** `07_error_...go`
*   **Konfigurasi & Lain-lain:** `08_config_example.go`, `09_graceful_shutdown.go`, `10_static_files.go`, `11_validation.go`
*   **Dokumentasi (Swagger):** `08_api_docs_swagger_annotation.go`
*   **Template Engine:** `09_template_...go` (HTML, Handlebars, Layouts)

*(Beberapa contoh kompleks yang sebelumnya bermasalah dengan versi v3 mungkin tidak disertakan di sini.)*

## Perbedaan Utama Fiber v3 vs v2

Berikut adalah beberapa pembaruan utama yang perlu diperhatikan saat belajar Fiber v3:

1.  **Dukungan Generics (Go 1.18+)**: API dan Parser di Fiber v3 memanfaatkan tipe generics lebih banyak untuk mengurangi *type assertions* berulang.
2.  **Prefork**: Konfigurasi `Prefork` bukan lagi di dalam struktur inisiasi awal `fiber.Config`. Anda mengaturnya di parameter tambahan saat memanggil `app.Listen(fiber.ListenConfig{ EnablePrefork: true })`.
3.  **Client Bawaan**: Peningkatan drastis pada klien HTTP internal untuk mengirim permintaan (*request*) dari backend ke layanan pihak ketiga.
4.  **Middleware yang Ditingkatkan**: Ada perubahan API di beberapa middleware (`/v3/middleware/...`), seperti `CSRF`, `Session`, dan `Recover`.
5.  **Penggabungan Status / Headers**: Beberapa konstanta `fiber.Status*` mungkin diperbarui agar sejalan dengan *Go's `net/http` package*.

## Cara Menjalankan Contoh

Untuk menghindari bentrok nama fungsi `main`, semua file telah diubah menjadi fungsi biasa dengan nama berawalan `Run...()`.

Buatlah sebuah file `main.go` di folder ini dengan isi:

```go
package main

import (
	"log"
)

func main() {
	log.Println("Menjalankan Contoh Aplikasi Dasar v3...")
	RunAppCreationExample() // Fungsi ini ada di dalam 01_app_creation_example.go
}
```

Lalu jalankan aplikasi Anda:
```bash
go run main.go
```

Selamat mengeksplorasi Fiber v3! 🎉
