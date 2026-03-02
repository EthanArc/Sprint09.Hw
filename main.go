package main

import (
	"fmt"
	"math/rand"
	"slices"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements. (+unit test)
// ////////////////////////////////////////////////////////////////////
func generateRandomElements(size int) []int {

	if size == 0 { //if we have nothing to use
		return nil
	}

	dataSlice := make([]int, size) // Creating slice for random data

	for v := 0; v < size; v++ { // Filling slice with random data
		dataSlice[v] = rand.Int()
	}

	return dataSlice
}

/////////////////////////////////////////////////////////////////////

// maximum returns the maximum number of elements.
///////////////////////////////////////////////////////////////////

func maximum(mass []int) int {

	if len(mass) == 0 { //Checking empty case
		return 0
	}

	return slices.Max(mass)

}

////////////////////////////////////////////////////////////////

// maxChunks returns the maximum number of elements in a chunks.
// //////////////////////////////////////////////////////////////
func maxChunks(mass []int) int {

	if len(mass) == 0 { //Checking empty case
		return 0
	}

	maxInEveryChunk := make([]int, CHUNKS) // In tis slice we will save maximum of every chunk

	var wtGrp sync.WaitGroup // Creating wating group

	sizeOfChunkPart := len(mass) / CHUNKS // Calculating size of chunk

	for v := 0; v < CHUNKS; v++ {
		wtGrp.Add(1) // Counting waitgroups

		chunkStartPosition := v * sizeOfChunkPart // finding chunk starting position

		chunkFinishPosition := 0

		if v == CHUNKS-1 { // finding chunk finishing position
			chunkFinishPosition = len(mass) // Last slidex include all numbers not multiple CHUNKS
		} else {
			chunkFinishPosition = (v + 1) * sizeOfChunkPart
		}

		chunkPart := mass[chunkStartPosition:chunkFinishPosition] //Chunk part for current routine

		go func(z int, chunkPart []int) { // anonymouse function
			defer wtGrp.Done()                      // Finishin routine
			maxInEveryChunk[z] = maximum(chunkPart) // Finding maximum in every can part
		}(v, chunkPart)
	}
	wtGrp.Wait()
	return maximum(maxInEveryChunk)
}

///////////////////////////////////////////////////////////////

func main() {

	//////////////////////////////////////////////////////////////////
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	numbers := generateRandomElements(SIZE)
	//////////////////////////////////////////////////////////////////////

	////////////////////////////////////////////////////////////////
	fmt.Println("Ищем максимальное значение в один поток")
	oneFlowStrTime := time.Now()                                                                    // Start time for one flow case
	oneFlowMax := maximum(numbers)                                                                  // Starting proces of max value searching in one flow
	oneFlowDur := time.Since(oneFlowStrTime).Milliseconds()                                         // Duratioin of one flow searching process
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", oneFlowMax, oneFlowDur) //Pushing results to terminal
	///////////////////////////////////////////////////////////////////////

	/////////////////////////////////////////////////////////////////////////////
	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	manyFlowsStrTime := time.Now()                              // Start time for many flows case
	manyFlowsMax := maxChunks(numbers)                          // Starting proces of max value searching in some flows
	manyFlowsDur := time.Since(manyFlowsStrTime).Milliseconds() // Duratioin of many flows searching process
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", manyFlowsMax, manyFlowsDur)
} /////////////////////////////////////////////////////////////////////////////////////////////////
