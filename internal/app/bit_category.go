package app

import (
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/julienschmidt/httprouter"
)

type Category struct {
	ID                int
	IBLOCK_SECTION_ID int
	NAME              string
	CODE              string
	Children          []*Category // Add a Children field to represent child nodes
}

func (m *Manager) BitCategory() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		db, err := m.B24Connect()
		if err != nil {
			fmt.Errorf("failed to connect to B24 database: %v", err)
			return
		}
		defer db.Close()

		// Execute the recursive query
		rows, err := db.Query("SELECT ID, IFNULL(IBLOCK_SECTION_ID, 0) AS IBLOCK_SECTION_ID, NAME, CODE FROM b_iblock_section WHERE IBLOCK_ID = 68")
		if err != nil {
			fmt.Errorf("Error executing query: %v", err)
			return
		}
		defer rows.Close()

		// Create a map to store categories by ID
		categoryMap := make(map[int]*Category)

		// Process the result set and build the category structure
		var rootCategories []*Category
		for rows.Next() {
			var (
				ID                int
				IBLOCK_SECTION_ID int
				NAME              string
				CODE              string
			)
			err := rows.Scan(&ID, &IBLOCK_SECTION_ID, &NAME, &CODE)
			if err != nil {
				fmt.Errorf("Error scanning row: %v", err)
				return
			}

			// category structure based on the row data
			category := &Category{
				ID:                ID,
				IBLOCK_SECTION_ID: IBLOCK_SECTION_ID,
				NAME:              NAME,
				CODE:              CODE,
				Children:          []*Category{}, // Initialize an empty slice for children
			}

			// Add the category to the map
			categoryMap[ID] = category

			// Check if this category has a parent
			if parent, exists := categoryMap[IBLOCK_SECTION_ID]; exists {
				// Link the category as a child to its parent
				parent.Children = append(parent.Children, category)
			} else {
				// This category is a root category
				rootCategories = append(rootCategories, category)
			}
		}
		m.jsonResponse(writer, http.StatusOK, rootCategories)
	}
}

// get catgory list for path
func (m *Manager) CategoryList() ([]*Category, error) {
	db, err := m.B24Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to B24 database: %v", err)
	}
	defer db.Close()

	// Execute the recursive query
	rows, err := db.Query("SELECT ID, IFNULL(IBLOCK_SECTION_ID, 0) AS IBLOCK_SECTION_ID, NAME, CODE FROM b_iblock_section WHERE IBLOCK_ID = 68")
	if err != nil {
		return nil, fmt.Errorf("Error executing query: %v", err)
	}
	defer rows.Close()

	// Create a map to store categories by ID
	categoryMap := make(map[int]*Category)

	// Process the result set and build the category structure
	var rootCategories []*Category
	for rows.Next() {
		var (
			ID                int
			IBLOCK_SECTION_ID int
			NAME              string
			CODE              string
		)
		err := rows.Scan(&ID, &IBLOCK_SECTION_ID, &NAME, &CODE)
		if err != nil {
			return nil, fmt.Errorf("Error scanning row: %v", err)
		}

		// category structure based on the row data
		category := &Category{
			ID:                ID,
			IBLOCK_SECTION_ID: IBLOCK_SECTION_ID,
			NAME:              NAME,
			CODE:              CODE,
			Children:          []*Category{}, // Initialize an empty slice for children
		}

		// Add the category to the map
		categoryMap[ID] = category

		// Check if this category has a parent
		if parent, exists := categoryMap[IBLOCK_SECTION_ID]; exists {
			// Link the category as a child to its parent
			parent.Children = append(parent.Children, category)
		} else {
			// This category is a root category
			rootCategories = append(rootCategories, category)
		}
	}

	return rootCategories, nil
}
func (m *Manager) BitCategoryList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		db, err := m.B24Connect()
		if err != nil {
			fmt.Errorf("failed to connect to B24 database: %v", err)
			return
		}
		defer db.Close()

		// Execute the recursive query
		rows, err := db.Query("SELECT ID, NAME, CODE FROM b_iblock_section WHERE IBLOCK_ID = 68")
		if err != nil {
			fmt.Errorf("Error executing query: %v", err)
			return
		}
		defer rows.Close()

		type Category struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
			Code string `json:"code"`
		}

		var categoryList []Category

		for rows.Next() {
			var category Category
			err := rows.Scan(&category.ID, &category.Name, &category.Code)
			if err != nil {
				http.Error(writer, fmt.Sprintf("Error scanning row: %v", err), http.StatusInternalServerError)
				return
			}
			categoryList = append(categoryList, category)
		}

		// Check for errors from iterating over rows.
		if err = rows.Err(); err != nil {
			http.Error(writer, fmt.Sprintf("Error iterating over rows: %v", err), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, categoryList)
	}
}
