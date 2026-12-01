package service

import "encoding/csv"
import "io"

// WriteUsersCSV streams rows as CSV; fields with commas are quoted.
func WriteUsersCSV(w io.Writer, rows [][]string) error { return csv.NewWriter(w).WriteAll(rows) }
