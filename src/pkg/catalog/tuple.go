package catalog

import (
	"bytes"
	"encoding/binary"
	"io"
)
type ValueTypeEnum int

const (
	TypeVarchar ValueTypeEnum = iota
	TypeInt32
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