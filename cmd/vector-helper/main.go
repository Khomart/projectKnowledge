package main

import (
	"log"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

func generateRandomVector(size int) []string {
	rand.Seed(time.Now().UnixNano()) // Seed the random number generator
	vector := make([]string, size)   // Create a slice to hold the vector

	for i := range vector {
		val := rand.Float64()*2 - 1                 // Generate a random float between -1 and 1
		str := strconv.FormatFloat(val, 'f', 4, 64) // Convert the float to a string()
		vector[i] = str                             // Generate a random float between -1 and 1
	}

	return vector
}

func main() {
	vectorSize := 1536
	vector := generateRandomVector(vectorSize)

	// Print the generated vector
	log.Println(strings.Join(vector, ", "))
}
