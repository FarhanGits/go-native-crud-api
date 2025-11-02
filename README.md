# Go Native Web API

Proyek REST-API sederhana yang dibuat menggunakan Go (Golang) native. Proyek ini bertujuan untuk mempraktikkan pemahaman dasar tentang:
* Pembuatan server HTTP di Go
* *Routing* permintaan (request)
* Implementasi operasi CRUD (Create, Read, Update, Delete)
* *Parsing* dan pengiriman respons JSON

## 📍 Endpoint API

API ini memuat beberapa endpoint untuk mengelola dua *resource*, yaitu **Category** dan **Product**.

### 1. Category
| Metode HTTP | Endpoint | Deskripsi |
| :--- | :--- | :--- |
| `GET` | `/categories` | Mengambil semua kategori. |
| `GET` | `/categories/detail?id=?` | Mengambil detail satu kategori berdasarkan ID dalam Parameter. |
| `POST` | `/categories/add` | Menambah kategori baru. |
| `POST` | `/categories/edit?id=?` | Memperbarui data kategori berdasarkan ID dalam Parameter. |
| `DELETE` | `/categories/delete?id=?` | Menghapus kategori berdasarkan ID dalam Parameter. |

### 2. Product
| Metode HTTP | Endpoint | Deskripsi |
| :--- | :--- | :--- |
| `GET` | `/products` | Mengambil semua produk. |
| `GET` | `/products/detail?id=?` | Mengambil detail satu produk berdasarkan ID dalam Parameter. |
| `POST` | `/products/add` | Menambah produk baru. |
| `POST` | `/products/edit?id=?` | Memperbarui data produk berdasarkan ID dalam Parameter. |
| `DELETE` | `/products/delete?id=?` | Menghapus produk berdasarkan ID dalam Parameter. |

## 🙇‍♂️ Acknowledgements

Proyek ini dibuat berdasarkan panduan dari tutorial oleh **[tegarpratama / ergardev]**. Telah dimodifikasi sedikit dari yang sebelumnya membuat web "HTML & Bootstrap" sederhana dengan backend Go, menjadi hanya REST API biasa. Saya sangat berterima kasih atas konten yang telah dibagikan.
* **YouTube Channel:** [[egardev](https://www.youtube.com/@egardev)]
* **GitHub Profile:** [[tegarpratama](https://github.com/tegarpratama)]
* **Repositori Asli:** [[go-crud-web](https://github.com/tegarpratama/go-crud-web)]

<!-- ## Lisensi -->

<!-- _Source code_ dari API publik ini dilindungi oleh [lisensi MIT](./LICENSE). -->