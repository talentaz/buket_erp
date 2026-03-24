package app

import (
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/julienschmidt/httprouter"
	"github.com/lib/pq"
)

type BouquetList struct {
	ID            int
	BouquetName   string
	BitCategoryID pq.Int64Array `json:"bitCategoryID"`
}

func (m *Manager) BitBouquetList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		search := request.URL.Query().Get("id_or_name")

		db, err := m.B24Connect()
		if err != nil {
			fmt.Errorf("failed to connect to B24 database: %v", err)
			return
		}
		defer db.Close()

		// Execute the SQL query
		rows, err := db.Query(`
			SELECT be.id, be.name, CONCAT('{', GROUP_CONCAT(bse.iblock_section_id), '}') AS iblock_section_ids
			FROM b_iblock_element AS be
			LEFT JOIN b_iblock_section_element AS bse ON be.id = bse.iblock_element_id
			WHERE be.iblock_id = 68 AND be.active = "Y" 
			AND (be.id LIKE ? OR be.name LIKE ?)
			GROUP BY be.id
			ORDER BY be.id DESC
			LIMIT 50
		`, "%"+search+"%", "%"+search+"%")
		if err != nil {
			fmt.Errorf("Error executing query: %v", err)
			return
		}
		defer rows.Close()

		var bouquetList []BouquetList

		// Iterate through rows and collect results
		for rows.Next() {
			var bouquet BouquetList

			err := rows.Scan(&bouquet.ID, &bouquet.BouquetName, &bouquet.BitCategoryID)
			if err != nil {
				fmt.Printf("Error scanning row: %v", err)
				http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			bouquetList = append(bouquetList, bouquet)
		}

		m.jsonResponse(writer, http.StatusOK, bouquetList)
	}
}
