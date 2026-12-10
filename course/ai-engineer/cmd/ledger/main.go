// Print each passage address before loading the bulletin into PostgreSQL.
package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
)

type key struct {
	document string
	part     string
}

func inspect(input io.Reader, output io.Writer) error {
	reader := csv.NewReader(input)
	header, err := reader.Read()
	if err != nil {
		return err
	}
	if !slices.Equal(header, []string{"doc_id", "part_id", "body", "embedding"}) {
		return errors.New("expected columns doc_id,part_id,body,embedding")
	}
	seen := make(map[key]bool)
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		address := key{row[0], row[1]}
		if seen[address] || address.document == "" || address.part == "" {
			return fmt.Errorf("empty or duplicate address: %q %q", row[0], row[1])
		}
		seen[address] = true
		if _, err := fmt.Fprintf(output, "%s/%s  %s\n", row[0], row[1], row[2]); err != nil {
			return err
		}
	}
}

func main() {
	if err := inspect(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
