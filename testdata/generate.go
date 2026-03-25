//go:build ignore

package main

import (
	"log"

	"github.com/parquet-go/parquet-go"
)

func main() {
	dir := "testdata"

	generateSimple(dir)
	generateNested(dir)
	generateCompressed(dir)

	log.Println("All test fixtures generated successfully")
}

type SimpleRow struct {
	ID    int64   `parquet:"id"`
	Name  string  `parquet:"name"`
	Age   int32   `parquet:"age"`
	Score float64 `parquet:"score"`
}

func generateSimple(dir string) {
	path := dir + "/simple.parquet"
	rows := []SimpleRow{
		{ID: 1, Name: "Alice", Age: 30, Score: 95.5},
		{ID: 2, Name: "Bob", Age: 25, Score: 87.3},
		{ID: 3, Name: "Charlie", Age: 35, Score: 91.0},
		{ID: 4, Name: "Diana", Age: 28, Score: 88.7},
		{ID: 5, Name: "Eve", Age: 32, Score: 93.2},
	}
	if err := parquet.WriteFile(path, rows); err != nil {
		log.Fatalf("generating simple.parquet: %v", err)
	}
	log.Printf("Generated %s (%d rows)", path, len(rows))
}

type Address struct {
	Street string `parquet:"street"`
	City   string `parquet:"city"`
	Zip    string `parquet:"zip"`
}

type NestedRow struct {
	ID      int64             `parquet:"id"`
	Name    string            `parquet:"name"`
	Address Address           `parquet:"address"`
	Tags    []string          `parquet:"tags,list"`
	Props   map[string]string `parquet:"props"`
}

func generateNested(dir string) {
	path := dir + "/nested.parquet"
	rows := []NestedRow{
		{
			ID:      1,
			Name:    "Alice",
			Address: Address{Street: "123 Main St", City: "Springfield", Zip: "62701"},
			Tags:    []string{"admin", "active"},
			Props:   map[string]string{"role": "engineer", "level": "senior"},
		},
		{
			ID:      2,
			Name:    "Bob",
			Address: Address{Street: "456 Oak Ave", City: "Shelbyville", Zip: "62702"},
			Tags:    []string{"user"},
			Props:   map[string]string{"role": "designer"},
		},
		{
			ID:      3,
			Name:    "Charlie",
			Address: Address{Street: "789 Pine Rd", City: "Capital City", Zip: "62703"},
			Tags:    []string{"admin", "user", "moderator"},
			Props:   map[string]string{"role": "manager", "department": "engineering", "location": "remote"},
		},
	}
	if err := parquet.WriteFile(path, rows); err != nil {
		log.Fatalf("generating nested.parquet: %v", err)
	}
	log.Printf("Generated %s (%d rows)", path, len(rows))
}

type CompressedRow struct {
	ID      int64  `parquet:"id,snappy"`
	Name    string `parquet:"name,zstd"`
	Value   int32  `parquet:"value,snappy"`
	Comment string `parquet:"comment,zstd"`
}

func generateCompressed(dir string) {
	path := dir + "/compressed.parquet"
	rows := make([]CompressedRow, 100)
	for i := range rows {
		rows[i] = CompressedRow{
			ID:      int64(i + 1),
			Name:    randomName(i),
			Value:   int32(i * 10),
			Comment: randomComment(i),
		}
	}
	if err := parquet.WriteFile(path, rows); err != nil {
		log.Fatalf("generating compressed.parquet: %v", err)
	}
	log.Printf("Generated %s (%d rows)", path, len(rows))
}

var names = []string{"Alice", "Bob", "Charlie", "Diana", "Eve", "Frank", "Grace", "Hank"}
var comments = []string{
	"Good performance",
	"Needs review",
	"Excellent work",
	"Below average",
	"Outstanding",
	"Satisfactory",
	"Remarkable progress",
	"Needs improvement",
}

func randomName(i int) string {
	return names[i%len(names)]
}

func randomComment(i int) string {
	return comments[i%len(comments)]
}
