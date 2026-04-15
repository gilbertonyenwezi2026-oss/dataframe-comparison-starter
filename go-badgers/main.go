package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/apache/badgers/frame"
)

func main() {
	inputPath := filepath.Join("..", "data", "housesInput.csv")
	filterValue := int64(52)

	fmt.Println("badgers dataframe filter benchmark")
	fmt.Printf("Input file: %s\n", inputPath)
	fmt.Printf("Filter: age == %d\n\n", filterValue)

	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	ctx := context.Background()
	start := time.Now()

	df, err := frame.FromCsv(file)
	if err != nil {
		panic(err)
	}
	defer df.Release()

	mask, err := df.Col("age").EqualScalar(ctx, filterValue)
	if err != nil {
		panic(err)
	}
	defer mask.Release()

	filtered, err := df.Filter(ctx, mask)
	if err != nil {
		panic(err)
	}
	defer filtered.Release()

	elapsed := time.Since(start)

	fmt.Printf("Rows in source: %d\n", df.NumRows())
	fmt.Printf("Rows after filter: %d\n", filtered.NumRows())
	fmt.Printf("Elapsed time: %.6f seconds\n\n", elapsed.Seconds())
	fmt.Println(filtered)
}
