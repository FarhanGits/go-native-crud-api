package utils

import (
	"go-native-crud-api/config"
	"go-native-crud-api/model"
)

func GetAllCategories() []model.Category {
	rows, err := config.DB.Query(`SELECT * FROM categories`)
	if err != nil {
		panic(err)
	}

	defer rows.Close()

	var categories []model.Category
	for rows.Next() {
		var category model.Category
		err := rows.Scan(&category.Id, &category.Name, &category.CreatedAt, &category.UpdatedAt)

		if err != nil {
			panic(err)
		}
		categories = append(categories, category)
	}
	return categories
}

func CreateCategory(category model.Category) any {
	result, err := config.DB.Exec(`
		INSERT INTO categories (name, created_at, updated_at)
		VALUE (?, ?, ?)
		`,
		category.Name, category.CreatedAt, category.UpdatedAt,
	)

	if err != nil {
		panic(err)
	}

	return result
}

func DetailCategoryById(id int) model.Category {
	// QueryRow() = Ambil satu row saja
	row := config.DB.QueryRow(`SELECT id, name FROM categories WHERE id=?`, id)

	var category model.Category
	err := row.Scan(&category.Id, &category.Name)
	if err != nil {
		panic(err)
	}

	return category
}

func EditCategory(id int, category model.Category) bool {
	row, err := config.DB.Exec(`UPDATE categories SET name = ?, updated_at = ? WHERE id = ?`, category.Name, category.UpdatedAt, id)
	if err != nil {
		panic(err)
	}

	result, err := row.RowsAffected()
	if err != nil {
		panic(err)
	}

	return result > 0
}

func DeleteCategory(id int) {
	_, err := config.DB.Exec(`DELETE FROM categories WHERE id = ?`, id)
	if err != nil {
		panic(err)
	}
}
