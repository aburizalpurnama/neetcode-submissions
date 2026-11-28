func isValidSudoku(board [][]byte) bool {
	// buat hashmap untuk menyimpan nomor yang sudah muncul di kolom, baris, dan sub-box
	hashmap := make(map[string]bool)

	for i, rows := range board {
		for j, v := range rows {
			strV := string(v)
			if strV != "." {
				rowKey := fmt.Sprintf("row:%d:%s", i, strV)
				colKey := fmt.Sprintf("col:%d:%s", j, strV)
				boxKey := fmt.Sprintf("box:%d:%s", getBoxPosition(i, j), strV)

				// cek row
				if _, ok := hashmap[rowKey]; ok {
					return false
				}

				// cek col
				if _, ok := hashmap[colKey]; ok {
					return false
				}

				// cek box
				if _, ok := hashmap[boxKey]; ok {
					return false
				}

				hashmap[rowKey] = true
				hashmap[colKey] = true
				hashmap[boxKey] = true
			}
		}
	}

	return true
}

func getBoxPosition(a, b int) int {
	row := a / 3
	col := b / 3

	return (row * 3) + (col + 1)
}
