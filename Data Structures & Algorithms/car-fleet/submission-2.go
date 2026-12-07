/*
target = 10
cars = [(3, 3), (5, 2), (7, 1)]
          i
stack = [(7,1)]

fc := (7,1), fcs := (10-7)/1 = 3
bc := (5,2), bcs := (10-5)/2 = 2.5
2.5 <= 3

fc := (7,1), fcs := (10-7)/1 = 3
bc := (3,3), fcs := (10-3)/3 = 2.3

target = 10
cars = [(6,3), (8,2)]
          i
stack= [(8,2)]

fc = (8,2), fcs = (10-8)/2 = 1
bc = (6,3), bcs = (10-6)/3 = 1.3

*/
func carFleet(target int, position []int, speed []int) int {
    // Collect cars from position & speed in (pos, speed)
    cars := make([][]int, 0, len(position)-1)
    for i := range position {
        cars = append(cars, []int{position[i], speed[i]})
    }

    // Sort the cars in pos asc order
    sort.Slice(cars, func(i, j int) bool {
        return cars[i][0] < cars[j][0]
    })

    stack := make([][]int, 0, len(cars)-1)

    // Finding car flee backward
    for i := len(cars)-1; i >= 0; i-- {
        // If stack is empty, push the car to stack
        if len(stack) == 0 {
            stack = append(stack, cars[i])
            continue
        }

        backCar := cars[i]
        frontCar := stack[len(stack)-1]

        // Which one reaches the target faster?
        fcs := float64(target - frontCar[0]) / float64(frontCar[1])
        bcs := float64(target - backCar[0]) / float64(backCar[1])

        // If bcs > fcs, then we don't have a car flee, push back car to the top of the stack
        if bcs > fcs {
            stack = append(stack, backCar)
        }
    }

    return len(stack)
}
