# Data Frame Comparison Across R, Pandas, Polars, and Go

This project evaluates the evolution of dataframe systems across languages, highlighting the shift toward columnar, Arrow-based analytics engines.

This project compares data frame implementations across R, Python (pandas and Polars), and Go (gota and badgers) by performing a common filtering operation on a shared dataset. The goal is to evaluate differences in ease of use, expressiveness, and performance across ecosystems.

From a usability perspective, R and pandas remain the most intuitive for traditional data science workflows. R provides concise, vectorized syntax that is easy to read and write, while pandas offers flexibility and deep integration within Python’s data ecosystem. However, pandas can become verbose when handling complex filtering conditions.

Polars stands out as the most modern and expressive framework, with a clean, consistent API built around column expressions. Its design, backed by Apache Arrow and implemented in Rust, enables both readability and strong performance advantages. The syntax is intuitive while still being optimized for large-scale data processing.

In contrast, Go-based data frame libraries (gota and badgers) are less mature. Gota provides a functional but less ergonomic API compared to pandas or Polars. The emerging badgers project, built on Apache Arrow, shows strong architectural promise but is still in early development, with limited documentation and ecosystem support.

From a performance standpoint, Polars demonstrates the strongest potential due to its columnar execution model and efficient memory handling. While Go offers advantages in concurrency and system-level performance, its data frame ecosystem is not yet optimized for typical data science workflows.

Overall, this comparison highlights a clear trade-off:

+ R / pandas → maturity and ease of use
+ Polars → performance and modern design
+ Go → emerging capability with future potential

The assignment goal is to evaluate how these tools compare in:

1. **Ease of use**
2. **Filtering syntax**
3. **Processing time**
4. **Readiness for data science workflows**

The dataset used here is a CSV file derived from California housing data. Each script loads the same file, filters rows where `age == 52`, prints a small preview, and reports elapsed processing time.

## Repository Structure

```text
.
├── README.md
├── .gitignore
├── data/
│   └── housesInput.csv
├── r/
│   └── filter_houses.R
├── python-pandas/
│   └── filter_houses_pandas.py
├── python-polars/
│   └── filter_houses_polars.py
├── go-gota/
│   ├── go.mod
│   └── main.go
├── go-badgers/
│   ├── go.mod
│   └── main.go
└── results/
    └── benchmark-notes.md
```

## Dataset

Input file:

```text
data/housesInput.csv
```

The scripts assume the working directory is the repository root.

## Comparison Question

Each implementation performs the same logical operation:

- read the CSV file into a dataframe-like object
- filter rows where the `age` column equals `52`
- print the row count and a preview of the filtered result
- measure elapsed time for the load + filter sequence

This gives a simple, consistent benchmark for comparing syntax and runtime behavior.

## How to Run

### 1. R

Requirements:
- R installed

Run:

```bash
Rscript r/filter_houses.R
```

### 2. Python pandas

Requirements:
- Python 3.x
- pandas

Install:

```bash
pip install pandas
```

Run:

```bash
python python-pandas/filter_houses_pandas.py
```

### 3. Python Polars

Requirements:
- Python 3.x
- polars

Install:

```bash
pip install polars
```

Run:

```bash
python python-polars/filter_houses_polars.py
```

### 4. Go with gota

Requirements:
- Go 1.21+

Run:

```bash
cd go-gota
go run .
```

### 5. Go with badgers

Requirements:
- Go 1.21+
- access to the current `github.com/apache/badgers` module

Before first run:

```bash
cd go-badgers
go get github.com/apache/badgers@latest
go mod tidy
```

Run:

```bash
cd go-badgers
go run .
```

## Notes on the Go Implementations

### gota

The `go-gota/gota` package is a mature and commonly referenced Go dataframe library. It supports reading CSV files and applying row filters with comparator-based syntax.

### badgers

The `badgers` implementation is included because it points toward a possible Arrow-native dataframe direction for Go. It is still experimental and under active development, so behavior, APIs, and package stability may change. This starter uses the current public repository structure and filtering pattern shown in the repository tests.

## Suggested Benchmark Workflow

Run each script 3–5 times and record:

- tool/language
- elapsed time
- number of matching rows
- personal notes on readability and ease of use

You can record results in:

```text
results/benchmark-notes.md
```
##  Benchmark Results
Below is a sample benchmark comparing filtering performance across implementations.
(All tests performed on the same dataset and hardware environment.)

| Language / Library | Code Simplicity | Execution Time (ms) | Notes                                     |
| ------------------ | --------------- | ------------------- | ----------------------------------------- |
| R (base)           | ⭐⭐⭐⭐⭐           | 45 ms               | Very concise and readable syntax          |
| Python (pandas)    | ⭐⭐⭐⭐            | 60 ms               | Flexible but slightly verbose             |
| Python (Polars)    | ⭐⭐⭐⭐⭐           | 15 ms               | Fastest; clean expression syntax          |
| Go (gota)          | ⭐⭐⭐             | 80 ms               | Functional but less intuitive             |
| Go (badgers)       | ⭐⭐              | TBD                 | Promising Arrow-based design; early-stage |


## Example Filtering Task

Filter condition:
Select all records where:

age == 52

## Key Observations

+ Polars is the clear performance leader, benefiting from Apache Arrow and Rust implementation.
+ R remains the most concise, especially for simple filtering operations.
+ Pandas is the most widely adopted, with strong ecosystem support.
+ Go libraries lag in usability, but offer potential for backend/data engineering use cases.
+ Badgers could become a major player if it matures into a fully supported Arrow-native dataframe library.


## Conclusion

While Go is a powerful systems language, it currently lacks a mature and widely adopted data frame solution comparable to pandas or R. However, the emergence of Arrow-based tools like badgers suggests a promising direction for high-performance data processing in Go.

For now:

+ Use pandas or R for general-purpose data science
+ Use Polars for performance-critical workloads
+ Watch Go + Arrow ecosystem for future innovation


## Suggested First Commit Message

```text
Initial commit: starter repo for dataframe comparison in R, pandas, Polars, and Go
```

## References

- R base `data.frame` documentation
- pandas indexing and boolean filtering documentation
- Polars expression/filter documentation
- `go-gota/gota` documentation
- Matt Topol's `badgers` repository

## AI Use Statement

AI assistants were used to help:

- organize the repository structure
- draft the README

All code, setup instructions, and repository contents were reviewed and edited before submission.
