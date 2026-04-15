from pathlib import Path
from time import perf_counter

import polars as pl

INPUT_PATH = Path("data/housesInput.csv")
FILTER_VALUE = 52


def main() -> None:
    print("Polars dataframe filter benchmark")
    print(f"Input file: {INPUT_PATH}")
    print(f"Filter: age == {FILTER_VALUE}\n")

    start = perf_counter()
    df = pl.read_csv(INPUT_PATH)
    filtered = df.filter(pl.col("age") == FILTER_VALUE)
    elapsed = perf_counter() - start

    print(f"Rows in source: {df.height}")
    print(f"Rows after filter: {filtered.height}")
    print(f"Elapsed time: {elapsed:.6f} seconds\n")
    print(filtered.head(5))


if __name__ == "__main__":
    main()
