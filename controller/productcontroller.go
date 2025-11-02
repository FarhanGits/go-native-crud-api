package controller

import (
	"encoding/json"
	"go-native-crud-api/model"
	"go-native-crud-api/utils"
	"net/http"
	"strconv"
	"time"
)

func IndexProduct(res http.ResponseWriter, req *http.Request) {
	products := utils.GetAllProducts()

	if len(products) <= 0 {
		response := model.Response{
			StatusCode: http.StatusNotFound,
			Message:    "Produk tidak ada!",
			Data:       nil,
		}
		json.NewEncoder(res).Encode(response)
	}

	data := map[string]any{
		"products": products,
	}

	// fmt.Fprint(res, string(data))
	response := model.Response{
		StatusCode: http.StatusOK,
		Message:    "Berhasil mendapatkan semua produk!",
		Data:       data,
	}
	json.NewEncoder(res).Encode(response)
}

func AddProduct(res http.ResponseWriter, req *http.Request) {
	if req.Method == "GET" {
		response := model.Response{
			StatusCode: http.StatusOK,
			Message:    "Anda berada di URL 'Tambah Produk'",
			Data:       nil,
		}
		json.NewEncoder(res).Encode(response)
	}

	if req.Method == "POST" {
		var product model.Product

		categoryId, err := strconv.Atoi(req.FormValue("category_id"))
		if err != nil {
			panic(err)
		}

		stock, err := strconv.Atoi(req.FormValue("stock"))
		if err != nil {
			panic(err)
		}

		product.Name = req.FormValue("name")
		product.Category.Id = uint(categoryId)
		product.Stock = int(stock)
		product.Description = req.FormValue("description")
		product.CreatedAt = time.Now()
		product.UpdatedAt = time.Now()

		utils.CreateProduct(product)
		response := model.Response{
			StatusCode: http.StatusCreated,
			Message:    "Berhasil menambahkan 1(satu) produk!",
			Data:       product,
		}
		json.NewEncoder(res).Encode(response)
	}
}

func GetProductById(res http.ResponseWriter, req *http.Request) {
	if req.Method == "GET" {
		// Case jika id ditangkap menggunakan parameter di URL
		productId := req.URL.Query().Get("id")

		// // Case jika id ditangkap menggunakan form (biasanya berupa input hidden namun terdapat value id di dalamnya)
		// productId := req.FormValue("id")

		id, err := strconv.Atoi(productId)
		if err != nil {
			panic(err)
		}

		product := utils.DetailProductById(id)

		response := model.Response{
			StatusCode: http.StatusCreated,
			Message:    "Berhasil mendapatkan 1(satu) produk!",
			Data:       product,
		}
		json.NewEncoder(res).Encode(response)
	}
}

func EditProduct(res http.ResponseWriter, req *http.Request) {
	if req.Method == "POST" {
		// Case jika id ditangkap menggunakan parameter di URL
		productId := req.URL.Query().Get("id")

		// // Case jika id ditangkap menggunakan form (biasanya berupa input hidden namun terdapat value id di dalamnya)
		// productId := req.FormValue("id")

		id, err := strconv.Atoi(productId)
		if err != nil {
			panic(err)
		}

		// POTONGAN QUERY & Value Terisi (Jaga2 jika tidak semua atribut diedit)
		queries := []string{}
		product := []any{}

		product_name := req.FormValue("name")
		if product_name != "" {
			queries = append(queries, "name = ?")
			product = append(product, product_name)
		}

		product_categoryId := req.FormValue("category_id")
		if product_categoryId != "" {
			categoryId, err := strconv.Atoi(product_categoryId)
			if err != nil {
				panic(err)
			}
			queries = append(queries, "category_id = ?")
			product = append(product, categoryId)
		}

		product_stock := req.FormValue("stock")
		if product_stock != "" {
			stock, err := strconv.Atoi(product_stock)
			if err != nil {
				panic(err)
			}
			queries = append(queries, "stock = ?")
			product = append(product, stock)
		}

		product_description := req.FormValue("description")
		if product_description != "" {
			queries = append(queries, "description = ?")
			product = append(product, product_description)
		}

		// var product model.Product
		product_updatedAt := time.Now()
		queries = append(queries, "updated_at = ?")
		product = append(product, product_updatedAt)

		utils.EditProduct(queries, id, product)
		response := model.Response{
			StatusCode: http.StatusOK,
			Message:    "Berhasil mengubah 1(satu) produk!",
			Data:       utils.DetailProductById(id),
		}
		json.NewEncoder(res).Encode(response)
	}
}

func DeleteProduct(res http.ResponseWriter, req *http.Request) {
	if req.Method == "DELETE" {
		productId := req.URL.Query().Get("id")
		id, err := strconv.Atoi(productId)
		if err != nil {
			panic(err)
		}

		utils.DeleteProduct(id)
		response := model.Response{
			StatusCode: http.StatusOK,
			Message:    "Berhasil menghapus 1(satu) produk!",
			Data:       nil,
		}
		json.NewEncoder(res).Encode(response)
	}
}
