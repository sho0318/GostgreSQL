package main

import (
	"GostgreSQL/pkg/catalog"
	"GostgreSQL/pkg/storage"
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	BufferPoolSize = 5
)

func createSchema() *catalog.Schema {
	return &catalog.Schema{
        Columns: []*catalog.Column{
            {
                Name:      "id",
                ValueType: catalog.TypeInt32,
            },
            {
                Name:      "username",
                ValueType: catalog.TypeVarchar,
                Length:    32,
            },
            {
                Name:      "email",
                ValueType: catalog.TypeVarchar,
                Length:    255,
            },
        },
    }
}

func main() {
	dm, err := storage.NewDiskManager("gostgresql.db")
	if err != nil {
		fmt.Printf("Error opening database file: %v\n", err)
		return
	}
	defer dm.Close()

	bpm := storage.NewBufferPoolManager(BufferPoolSize, dm)

	schema := createSchema()
	c := catalog.NewCatalog(bpm)
	table, err := c.CreateTable("users", schema)
	if err != nil {
		fmt.Printf("Error creating table: %v\n", err)
		return
	}

	tableHeap := storage.NewTableHeap(bpm, table.FirstPageID)

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("gostgresql > ")
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if line == ".exit" {
			fmt.Println("Bye!")
			break
		}

		parts := strings.Fields(line)
		command := parts[0]

		switch command {
		case "insert":
			tuple, err := catalog.ParseTuple(parts[1:], table.Schema)
			if err != nil {
				fmt.Printf("Error parsing data: %v\n", err)
				continue
			}

			buf := tuple.Serialize(table.Schema)
			_, err = tableHeap.InsertTuple(buf)
			if err != nil {
				fmt.Printf("Error failed to write record: %v\n", err)
				continue
			}

			fmt.Println("Executed.")

		case "select":
			rows, err := tableHeap.SelectAll()
			if err != nil {
				fmt.Printf("Error selecting tuples: %v\n", err)
				continue
			}

			tuples, err := catalog.DeserializeTuples(rows, table.Schema)
			if err != nil {
				fmt.Printf("Error decoding tuples: %v\n", err)
				continue
			}

			if err := printTable(os.Stdout, table.Schema, tuples); err != nil {
    			fmt.Printf("Error displaying tuples: %v\n", err)
			}
			
		default:
			fmt.Printf("Unrecognized command: '%s'\n", command)
		}
	}
}
