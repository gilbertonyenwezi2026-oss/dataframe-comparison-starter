package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

func main() {
	inputPath := filepath.Join("..", "data", "housesInput.csv")
	filterValue := 52

	fmt.Println("gota dataframe filter benchmark")
	fmt.Printf("Input file: %s\n", inputPath)
	fmt.Printf("Filter: age == %d\n\n", filterValue)

	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	start := time.Now()
	df := dataframe.ReadCSV(file)
	filtered := df.Filter(
		dataframe.F{Colname: "age", Comparator: series.Eq, Comparando: filterValue},
	)
	elapsed := time.Since(start)

	fmt.Printf("Rows in source: %d\n", df.Nrow())
	fmt.Printf("Rows after filter: %d\n", filtered.Nrow())
	fmt.Printf("Elapsed time: %.6f seconds\n\n", elapsed.Seconds())

	previewRows := 5
	if filtered.Nrow() < previewRows {
		previewRows = filtered.Nrow()
	}
	fmt.Println(filtered.Subset(makeRange(previewRows)))
}

func makeRange(n int) []int {
	rows := make([]int, n)
	for i := 0; i < n; i++ {
		rows[i] = i
	}
	return rows
}
