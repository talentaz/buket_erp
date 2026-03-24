package app

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/julienschmidt/httprouter"
)

func (m *Manager) BitBouquetGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		db, err := m.B24Connect()
		if err != nil {
			fmt.Errorf("failed to connect to B24 database: %v", err)
			return
		}
		defer db.Close()

		bouquetID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		query := `
			SELECT be.id, be.name, CONCAT('{', GROUP_CONCAT(bse.iblock_section_id), '}') AS iblock_section_ids
			FROM b_iblock_element AS be
			LEFT JOIN b_iblock_section_element AS bse ON be.id = bse.iblock_element_id
			WHERE be.id = ?
			GROUP BY be.id
		`

		rows, err := db.Query(query, bouquetID)
		if err != nil {
			fmt.Errorf("failed to execute SQL query: %v", err)
			m.jsonResponseError(writer, errors.New("failed to execute SQL query"), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		// Process query result
		var bouquet BouquetList
		for rows.Next() {
			err := rows.Scan(&bouquet.ID, &bouquet.BouquetName, &bouquet.BitCategoryID)
			if err != nil {
				fmt.Errorf("failed to scan row: %v", err)
				m.jsonResponseError(writer, errors.New("failed to process query result"), http.StatusInternalServerError)
				return
			}
			// Add other fields processing as needed
		}

		// Send JSON response
		m.jsonResponse(writer, http.StatusOK, bouquet)
	}
}
