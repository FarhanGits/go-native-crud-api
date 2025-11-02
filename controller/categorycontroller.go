package controller

import (
	"encoding/json"
	"go-native-crud-api/model"
	"go-native-crud-api/utils"
	"net/http"
	"strconv"
	"time"
)

func IndexCategory(res http.ResponseWriter, req *http.Request) {
	categories := utils.GetAllCategories()
	data := map[string]any{
		"categories": categories,
	}

	// fmt.Fprint(res, string(data))
	response := model.Response{
		StatusCode: http.StatusOK,
		Message:    "Berhasil mendapatkan semua kategori!",
		Data:       data,
	}
	json.NewEncoder(res).Encode(response)
}

func AddCategory(res http.ResponseWriter, req *http.Request) {
	if req.Method == "GET" {
		response := model.Response{
			StatusCode: http.StatusOK,
			Message:    "Anda di URL 'Tambah Kategori'",
			Data:       nil,
		}
		json.NewEncoder(res).Encode(response)
	}

	if req.Method == "POST" {
		var category model.Category
		category.Name = req.FormValue("name")
		category.CreatedAt = time.Now()
		category.UpdatedAt = time.Now()

		utils.CreateCategory(category)

		// fmt.Fprint(res, "Kategori berhasil ditambahkan!")
		response := model.Response{
			StatusCode: http.StatusCreated,
			Message:    "Kategori berhasil ditambahkan!",
			Data:       category,
		}
		json.NewEncoder(res).Encode(response)
	}
}

func GetCategoryById(res http.ResponseWriter, req *http.Request) {
	if req.Method == "GET" {
		// Case jika id ditangkap menggunakan parameter di URL
		categoryId := req.URL.Query().Get("id")

		// // Case jika id ditangkap menggunakan form (biasanya berupa input hidden namun terdapat value id di dalamnya)
		// categoryId := req.FormValue("id")
		id, err := strconv.Atoi(categoryId)
		if err != nil {
			panic(err)
		}

		category := utils.DetailCategoryById(id)
		response := model.Response{
			StatusCode: http.StatusOK,
			Message:    "Berhasil mendapatkan satu kategori!",
			Data:       category,
		}
		json.NewEncoder(res).Encode(response)
	}
}

func EditCategory(res http.ResponseWriter, req *http.Request) {
	if req.Method == "POST" {
		// Ambil id dari parameter dulu, atau bisa lewat FormValue() jika Front-End menaruh id dalam input-hidden
		idString := req.URL.Query().Get("id")
		id, err := strconv.Atoi(idString)
		if err != nil {
			panic(err)
		}

		var category model.Category
		category.Name = req.FormValue("name")
		category.UpdatedAt = time.Now()

		utils.EditCategory(id, category)
		response := model.Response{
			StatusCode: http.StatusOK,
			Message:    "Berhasil mengubah satu kategori!",
			Data:       utils.DetailCategoryById(id),
		}
		json.NewEncoder(res).Encode(response)
	}
}

func DeleteCategory(res http.ResponseWriter, req *http.Request) {
	if req.Method == "DELETE" {
		// Ambil id dari parameter dulu
		idString := req.URL.Query().Get("id")
		id, err := strconv.Atoi(idString)
		if err != nil {
			panic(err)
		}

		utils.DeleteCategory(id)
		response := model.Response{
			StatusCode: http.StatusOK,
			Message:    "Berhasil menghapus satu kategori!",
			// Data:       utils.DetailCategoryById(id),
		}
		json.NewEncoder(res).Encode(response)
	}
}
