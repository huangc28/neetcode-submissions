func isValidSudoku(board [][]byte) bool {
	var rows [9][9]bool
	var cols [9][9]bool
	var boxes [9][9]bool

	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			if board[y][x] == '.' {
				continue
			}

			// check if num exists in rows & cols
			// (4,4) -> belongs to box label 4
			num := board[y][x] - '1'		
			// 4/3=1, 1*3=3, y=3. 4/3=1, x=1
			box := (y / 3) * 3 + (x / 3)
			if rows[y][num] || cols[x][num] || boxes[box][num] {
				return false
			}

			rows[y][num] = true
			cols[x][num] = true
			boxes[box][num] = true
		}
	}

	return true
}
