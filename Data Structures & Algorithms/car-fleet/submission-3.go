/*
target=10
position=[1,4]
speed=[3,2]
[(1,3), (4,2)]
         i
stack=[(4,2)]

Iterate from the last fleet, if stack is empty, push a car fleet to the stack.
compare the rate of current fleet to the fleet on top of the stack. If current fleet 
has faster rate than front fleet because they merges, we don't form a new fleet. 
If current fleet has slower rate than front fleet, we form a new fleet since they don't merge
*/
func carFleet(target int, position []int, speed []int) int {
	fleets := make([][2]int, 0, len(speed)) 
	stack := make([][2]int, 0, len(speed))
	
	for i, pos := range position {
		fleets = append(fleets, [2]int{pos, speed[i]}) // pos, speed
	}	

	// sort fleets in position asc order
	sort.Slice(fleets, func(i, j int) bool {
		return fleets[i][0] < fleets[j][0]
	})	

	for i := len(fleets)-1; i >= 0; i-- {
		if len(stack) == 0 {
			stack = append(stack, fleets[i])
			continue
		}

		// Compare curr fleet speed rate with fleet at the top of the stack.
		back, front := fleets[i], stack[len(stack)-1]
		backspeed := float64(target - back[0]) / float64(back[1])
	 	frontspeed := float64(target - front[0]) / float64(front[1])

		// If curr speed is slower (less than) than the front, we have a car fleet
		if backspeed > frontspeed {
			stack = append(stack, back)
		}
	}	

	return len(stack)
}