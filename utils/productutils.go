package utils

import (
	"database/sql"
	"fmt"
	"go-native-crud-api/config"
	"go-native-crud-api/model"
	"strings"
)

func GetAllProducts() []model.Product {
	rows, err := config.DB.Query(`
		SELECT products.id, products.name, categories.name as category_name, products.stock, products.description, products.created_at, products.updated_at
		FROM products
		JOIN categories ON products.category_id = categories.id
	`)
	if err != nil {
		panic(err)
	}

	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var product model.Product
		err := rows.Scan(&product.Id, &product.Name, &product.Category.Name, &product.Stock, &product.Description, &product.CreatedAt, &product.UpdatedAt)

		if err != nil {
			panic(err)
		}

		products = append(products, product)
	}
	return products
}

func CreateProduct(product model.Product) sql.Result {
	result, err := config.DB.Exec(`
		INSERT INTO products (name, category_id, stock, description, created_at, updated_at)
		VALUE (?, ?, ?, ?, ?, ?)
		`,
		product.Name, product.Category.Id, product.Stock, product.Description, product.CreatedAt, product.UpdatedAt,
	)

	if err != nil {
		panic(err)
	}

	return result
}

func DetailProductById(id int) model.Product {
	row := config.DB.QueryRow(`
		SELECT products.id, products.name, categories.id as category_id, categories.name as category_name, products.stock, products.description, products.created_at, products.updated_at
		FROM products
		JOIN categories ON products.category_id = categories.id
		WHERE products.id=?
		`,
		id)

	var product model.Product
	err := row.Scan(&product.Id, &product.Name, &product.Category.Id, &product.Category.Name, &product.Stock, &product.Description, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		panic(err)
	}
	return product
}

func EditProduct(queries []string, id int, product []any) bool {
	query := fmt.Sprintf("UPDATE products SET %s WHERE id = %d", strings.Join(queries, ", "), id)

	row, err := config.DB.Exec(query, product...)
	if err != nil {
		panic(err)
	}

	result, err := row.RowsAffected()
	if err != nil {
		panic(err)
	}
	return result > 0
}

func DeleteProduct(id int) {
	_, err := config.DB.Exec(`DELETE FROM products WHERE id = ?`, id)
	if err != nil {
		panic(err)
	}
}
