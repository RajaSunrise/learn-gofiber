# Panduan Lengkap Belajar Go Fiber v2 🚀

Ini adalah folder khusus untuk mempelajari **Go Fiber versi 2**.

Versi ini adalah versi yang sangat stabil dan banyak digunakan di produksi. Jika Anda memelihara sistem lama atau baru belajar Go Fiber dari awal, ini adalah tempat yang bagus untuk memulai!

## Daftar Isi Contoh

Di dalam folder ini, Anda akan menemukan banyak file `*.go` yang mendemonstrasikan berbagai fitur dari Fiber v2:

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

## Cara Menjalankan Contoh

Untuk menghindari bentrok nama fungsi `main`, semua file telah diubah menjadi fungsi biasa dengan nama berawalan `Run...()`.

Untuk mencoba salah satu fitur, buatlah sebuah file `main.go` di folder ini dengan isi seperti berikut:

```go
package main

import (
	"log"
	// Import package fiberv2 (folder ini sendiri) jika main.go berada di luarnya.
	// Jika main.go di dalam folder yang sama, Anda tinggal memanggil fungsinya.
)

func main() {
	log.Println("Menjalankan Contoh Aplikasi Dasar...")
	RunAppCreationExample()
}
```

Kemudian jalankan dengan:
```bash
go run main.go
```

*(Atau ganti `RunAppCreationExample()` dengan fungsi lain yang ingin Anda pelajari)*

## Catatan Penting untuk Fiber v2

*   Di Fiber v2, fitur **Prefork** diatur melalui `fiber.Config{ Prefork: true }` saat inisialisasi aplikasi.
*   Banyak middleware (seperti Logger, Recover, dll.) diimpor melalui path `github.com/gofiber/fiber/v2/middleware/...`.

Selamat Belajar! 🎉
