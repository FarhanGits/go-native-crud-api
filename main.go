package main

import (
	"fmt"
	"go-native-crud-api/config"
	"go-native-crud-api/controller"
	"log"
	"net/http"
)

func main() {
	config.ConnectDB()

	// // List Endpoint

	// 1. Main (Bisa dipisah seperti endpoint yg lain)
	http.HandleFunc("/", func(res http.ResponseWriter, req *http.Request) {
		fmt.Fprintf(res, "Welcome to Go API Basic!")
	})

	// 2. Category
	http.HandleFunc("/categories", controller.IndexCategory)
	http.HandleFunc("/categories/detail", controller.GetCategoryById)
	http.HandleFunc("/categories/add", controller.AddCategory)
	http.HandleFunc("/categories/edit", controller.EditCategory)
	http.HandleFunc("/categories/delete", controller.DeleteCategory)

	// 3. Product
	http.HandleFunc("/products", controller.IndexProduct)
	http.HandleFunc("/products/detail", controller.GetProductById)
	http.HandleFunc("/products/add", controller.AddProduct)
	http.HandleFunc("/products/edit", controller.EditProduct)
	http.HandleFunc("/products/delete", controller.DeleteProduct)

	// port := os.Getenv("PORT")
	log.Println("Server running on Port 8080 (http://localhost:8080)")
	http.ListenAndServe(":8080", nil)
}
