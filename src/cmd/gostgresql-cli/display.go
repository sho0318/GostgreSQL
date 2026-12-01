package main

import (
    "GostgreSQL/pkg/catalog"
    "fmt"
    "io"
    "strconv"
    "strings"
    "unicode/utf8"
)

func printTable(w io.Writer, schema *catalog.Schema, tuples []*catalog.Tuple) error {
    if schema == nil || len(schema.Columns) == 0 {
        return fmt.Errorf("table schema must have columns")
    }

    header := make([]string, len(schema.Columns))
    for i, column := range schema.Columns {
        if column == nil {
            return fmt.Errorf("column %d is nil", i)
        }
        switch column.ValueType {
        case catalog.TypeInt32, catalog.TypeVarchar:
        default:
            return fmt.Errorf("unsupported type for column %q", column.Name)
        }
        header[i] = column.Name
    }

    rows := [][]string{header}
    for i, tuple := range tuples {
        if tuple == nil || len(tuple.Values) != len(header) {
            return fmt.Errorf("row %d: invalid column count", i)
        }

        row := make([]string, len(header))
        for j, column := range schema.Columns {
            value := tuple.Values[j]
            if value == nil || value.ValueType != column.ValueType {
                return fmt.Errorf("row %d, column %q: invalid value", i, column.Name)
            }

            switch column.ValueType {
            case catalog.TypeInt32:
                row[j] = strconv.FormatInt(int64(value.Int), 10)
            case catalog.TypeVarchar:
                row[j] = value.Str
            }
        }
        rows = append(rows, row)
    }

    widths := make([]int, len(header))
    for _, row := range rows {
        for i, cell := range row {
            // 改行やタブが表の構造を壊さないようにする。
            cell = strings.NewReplacer(
                "\n", `\n`, "\r", `\r`, "\t", `\t`,
            ).Replace(cell)
            row[i] = cell
            widths[i] = max(widths[i], utf8.RuneCountInString(cell))
        }
    }

    var out strings.Builder
    writeBorder := func() {
        out.WriteByte('+')
        for _, width := range widths {
            out.WriteString(strings.Repeat("-", width+2))
            out.WriteByte('+')
        }
        out.WriteByte('\n')
    }

    writeBorder()
    for i, row := range rows {
        out.WriteByte('|')
        for j, cell := range row {
            fmt.Fprintf(&out, " %-*s |", widths[j], cell)
        }
        out.WriteByte('\n')
        if i == 0 {
            writeBorder()
        }
    }
    if len(tuples) > 0 {
        writeBorder()
    }

    _, err := io.WriteString(w, out.String())
    return err
}