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
			tuple, err := catalog.ParseTuple(parts[1:], schema)
			if err != nil {
				fmt.Printf("Error parsing data: %v\n", err)
				continue
			}

			buf := tuple.Serialize(schema)
			_, err = tableHeap.InsertTuple(buf)
			if err != nil {
				fmt.Printf("Error failed to write record: %v\n", err)
				continue
			}

			fmt.Println("Executed.")

		case "select":
			recordsNumber, err := dm.NumRecords()
			if err != nil {
				fmt.Printf("Error counting records: %v\n", err)
				continue
			}

			fmt.Printf("| %-10s | %-20s | %-40s |\n", "ID", "UserName", "Email")
			fmt.Println("| ---------- | -------------------- | ---------------------------------------- |")
			
			for i := 0; i < recordsNumber; i++ {
				buf, err := dm.ReadRecord(i)
				if err != nil {
					fmt.Printf("Error reading index %d record: %v\n", i, err)
					continue
				}

				user := storage.DeserializeUser(buf)
				fmt.Printf("| %-10d | %-20s | %-40s |\n", user.ID, user.Username, user.Email)
			}
		default:
			fmt.Printf("Unrecognized command: '%s'\n", command)
		}
	}
}
