from pathlib import Path
from time import perf_counter

import pandas as pd

INPUT_PATH = Path("data/housesInput.csv")
FILTER_VALUE = 52


def main() -> None:
    print("pandas dataframe filter benchmark")
    print(f"Input file: {INPUT_PATH}")
    print(f"Filter: age == {FILTER_VALUE}\n")

    start = perf_counter()
    df = pd.read_csv(INPUT_PATH)
    filtered = df.loc[df["age"] == FILTER_VALUE]
    elapsed = perf_counter() - start

    print(f"Rows in source: {len(df)}")
    print(f"Rows after filter: {len(filtered)}")
    print(f"Elapsed time: {elapsed:.6f} seconds\n")
    print(filtered.head(5).to_string(index=False))


if __name__ == "__main__":
    main()
