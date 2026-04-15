input_path <- "data/housesInput.csv"
filter_value <- 52

cat("R dataframe filter benchmark\n")
cat("Input file:", input_path, "\n")
cat("Filter: age ==", filter_value, "\n\n")

start_time <- Sys.time()

df <- read.csv(input_path)
filtered <- subset(df, age == filter_value)

end_time <- Sys.time()
elapsed <- as.numeric(difftime(end_time, start_time, units = "secs"))

cat("Rows in source:", nrow(df), "\n")
cat("Rows after filter:", nrow(filtered), "\n")
cat(sprintf("Elapsed time: %.6f seconds\n\n", elapsed))

print(utils::head(filtered, 5))
