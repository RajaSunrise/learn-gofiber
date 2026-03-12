# Panduan Lengkap Belajar Go Fiber 🚀

Selamat datang di panduan lengkap untuk mempelajari **Go Fiber**.

Kami menyediakan contoh dan panduan untuk kedua versi populer dari Go Fiber:
- [Go Fiber v2](fiber-v2/)
- [Go Fiber v3](fiber-v3/)

Silakan navigasi ke direktori masing-masing untuk mempelajari cara penggunaan, contoh kode, dan fitur spesifik untuk versi yang Anda pilih.

## Cara Menggunakan Repositori Ini

Setiap folder versi berisi berbagai file contoh dengan topik tertentu:
* `01_app_creation_example.go` - Pembuatan aplikasi dasar
* `02_routing...go` - Berbagai contoh routing
* `03_middleware...go` - Penggunaan middleware
* ... dan banyak lagi.

Karena kode-kode tersebut telah dimasukkan ke dalam paket `fiberv2` dan `fiberv3` untuk menghindari konflik nama, Anda dapat membuat file `main.go` di dalam direktori tersebut dan memanggil fungsi `Run*` spesifik yang ingin Anda uji, contohnya:

```go
package main

import (
	"fiber-v3"
)

func main() {
	fiberv3.RunAppCreationExample()
}
```

Kemudian jalankan:

```bash
cd fiber-v3
go run main.go
```
