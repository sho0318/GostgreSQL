package main

import (
	"GostgreSQL/pkg/storage"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	dm, err := storage.NewDiskManager("gostgresql.db")
	if err != nil {
		fmt.Printf("Error opening database file: %v\n", err)
		return
	}
	defer dm.Close()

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
			if len(parts) < 4 {
				fmt.Println("Usage: insert <id> <username> <email>")
				continue
			}

			idParsed, err := strconv.ParseUint(parts[1], 10, 32)
			if err != nil {
				fmt.Println("Invalid ID")
				continue
			}

			user := &storage.User{
				ID:       uint32(idParsed),
				Username: parts[2],
				Email:    parts[3],
			}

			buf := storage.SerializeUser(user)
			err = dm.WriteRecord(buf)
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
