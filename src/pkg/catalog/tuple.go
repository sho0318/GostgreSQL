package catalog

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strconv"
)
type ValueTypeEnum int

const (
	TypeVarchar ValueTypeEnum = iota
	TypeInt32
)

var (
	ErrInvalidColumnCount = errors.New("Invalid column count")
	ErrInvalidStringLength = errors.New("Invalid string length")
)

type Value struct {
	ValueType ValueTypeEnum
	Int       int32
	Str       string
}

type Tuple struct {
	Values []*Value
}

type Column struct {
	Name      string
	ValueType ValueTypeEnum
	Length    uint16
}

type Schema struct {
	Columns []*Column
}

// Tupleからバイト列へシリアライズする処理
func (t *Tuple) Serialize(schema *Schema) []byte {
	var buf bytes.Buffer

	for index, value := range t.Values {
		switch schema.Columns[index].ValueType {
		case TypeInt32:
			_ = binary.Write(&buf, binary.BigEndian, value.Int)
		case TypeVarchar:
			_ = binary.Write(&buf, binary.BigEndian, uint16(len(value.Str)))
			buf.WriteString(value.Str)
		}
	}

	return buf.Bytes()
}

func DeserializeTuples(dataList [][]byte, schema *Schema) ([]*Tuple, error) {
	var tuples []*Tuple
	for _, data := range dataList {
		tuple, err := DeserializeTuple(data, schema)
		if err != nil {
			return nil, err
		}

		tuples = append(tuples, tuple)
	}
	return tuples, nil
}

// バイト列からTupleへデシリアライズする処理
func DeserializeTuple(data []byte, schema *Schema) (*Tuple, error) {
	reader := bytes.NewReader(data)
	values := make([]*Value, 0, len(schema.Columns))
	
	for _, column := range schema.Columns {
		switch column.ValueType {
		case TypeInt32:
			var val int32
			if err := binary.Read(reader, binary.BigEndian, &val); err != nil {
				return nil, err
			}
			values = append(values, &Value{
				ValueType: TypeInt32,
				Int:       val,
			})

		case TypeVarchar:
			var length uint16
			if err := binary.Read(reader, binary.BigEndian, &length); err != nil {
				return nil, err
			}

			strBytes := make([]byte, length)
			if _, err := io.ReadFull(reader, strBytes); err != nil {
				return nil, err
			}

			values = append(values, &Value{
				ValueType: TypeVarchar,
				Str:       string(strBytes),
			})
		}
	}

	return &Tuple{Values: values}, nil
}

func ParseTuple(strValues []string, schema *Schema) (*Tuple, error) {
	if len(strValues) != len(schema.Columns) {
		return nil, ErrInvalidColumnCount
	}

	var values []*Value
	for idx, strValue := range strValues {
		column := schema.Columns[idx]

		var value *Value
		switch column.ValueType {
		case TypeInt32:
			parsed, err := strconv.ParseInt(strValue, 10, 32)
			if err != nil {
				return nil, fmt.Errorf("invalid int32 value %q: %w", strValue, err)
			}

			value = &Value {
				ValueType: TypeInt32,
				Int: int32(parsed),
			}
		case TypeVarchar:
			if len(strValue) > int(column.Length) {
				return nil, ErrInvalidStringLength
			}
			value = &Value {
				ValueType: TypeVarchar,
				Str: strValue,
			}
		}

		values = append(values, value)
	}

	return &Tuple{Values: values}, nil
}