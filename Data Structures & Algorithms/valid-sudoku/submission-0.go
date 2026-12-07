/*
row_0_1: true
row_1_2: true
col_0_2: true
sub_0_0_1: true -> means 1 exists in 0_0_board
sub_1_0_1: true -> means 1 exists in 1_0_board

skip empty grid
*/
func isValidSudoku(board [][]byte) bool {	
	rcmap := make(map[string]bool)
	submap := make(map[string]bool)

	// Iterate through the board
	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board[y]); x++ {
			if board[y][x] == '.' {
				continue
			}

			// check if current position exists in current row / col
			rowkey := fmt.Sprintf("row_%d_%d", y, board[y][x])
			colkey := fmt.Sprintf("col_%d_%d", x, board[y][x])
			
			existsInRow := rcmap[rowkey]	
			existsInCol := rcmap[colkey]	
			
			if existsInRow || existsInCol {
				return false
			}

			rcmap[rowkey] = true
			rcmap[colkey] = true

			// check if current position exists in subboard row / col
			// 0 % 3 = 0
			// 1 % 3 = 1
			// 2 % 3 = 
			suby := y / 3
			subx := x / 3
			subkey := fmt.Sprintf("sub_%d_%d_%d", suby, subx, board[y][x])
			if existsInSub := submap[subkey]; existsInSub {
				return false
			}
			
			submap[subkey] = true
		}
	}

	return true
}
