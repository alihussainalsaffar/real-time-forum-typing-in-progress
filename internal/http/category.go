package handlers

/**
 * FILE: category.go
 * PURPOSE: Logic for fetching available forum categories.
 */

import (
	"encoding/json"
	"net/http"
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"
)

/**
 * METHOD: GetCategoriesHandler
 * PURPOSE: Retrieves all categories from the database.
 * OUTPUT: JSON list of Category objects (ID and Name).
 */
func GetCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	// Query the 'categories' table
	rows, err := db.DB.Query("SELECT id, name FROM categories")
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		// Map the database columns (id, name) into our Category struct
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			continue
		}
		categories = append(categories, c)
	}

	// Send the list to the browser as JSON
	json.NewEncoder(w).Encode(categories)
}
