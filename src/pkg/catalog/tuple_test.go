package catalog

import (
	"testing"
	"GostgreSQL/pkg/storage"
)

func TestTuple_SerializeDeserialize(t *testing.T) {
	// 1. スキーマの定義 (ID: Int32, Name: Varchar, Age: Int32, Email: Varchar)
	schema := &Schema{
		Columns: []*Column{
			{Name: "id", ValueType: TypeInt32, Length: 4},
			{Name: "name", ValueType: TypeVarchar, Length: 255},
			{Name: "age", ValueType: TypeInt32, Length: 4},
			{Name: "email", ValueType: TypeVarchar, Length: 255},
		},
	}

	// 2. 元のタプルデータの作成
	originalTuple := &Tuple{
		Values: []*Value{
			{ValueType: TypeInt32, Int: 101},
			{ValueType: TypeVarchar, Str: "Alice Smith"},
			{ValueType: TypeInt32, Int: 28},
			{ValueType: TypeVarchar, Str: "alice@example.com"},
		},
	}

	// 3. シリアライズ
	data := originalTuple.Serialize(schema)
	if len(data) == 0 {
		t.Fatalf("Serialize returned empty byte slice")
	}

	// 4. デシリアライズ
	deserializedTuple, _ := DeserializeTuple(data, schema)

	// 5. カラム数と値の検証
	if len(deserializedTuple.Values) != len(originalTuple.Values) {
		t.Fatalf("Values length mismatch. Expected: %d, Got: %d",
			len(originalTuple.Values), len(deserializedTuple.Values))
	}

	for i, expectedVal := range originalTuple.Values {
		actualVal := deserializedTuple.Values[i]

		if actualVal.ValueType != expectedVal.ValueType {
			t.Errorf("Column [%d] Type mismatch. Expected: %v, Got: %v",
				i, expectedVal.ValueType, actualVal.ValueType)
		}

		switch expectedVal.ValueType {
		case TypeInt32:
			if actualVal.Int != expectedVal.Int {
				t.Errorf("Column [%d] Int mismatch. Expected: %d, Got: %d",
					i, expectedVal.Int, actualVal.Int)
			}
		case TypeVarchar:
			if actualVal.Str != expectedVal.Str {
				t.Errorf("Column [%d] Str mismatch. Expected: '%s', Got: '%s'",
					i, expectedVal.Str, actualVal.Str)
			}
		}
	}
}

func TestTuple_IntegrationWithSlottedPage(t *testing.T) {
	// 1. スキーマの定義
	schema := &Schema{
		Columns: []*Column{
			{Name: "product_id", ValueType: TypeInt32, Length: 4},
			{Name: "title", ValueType: TypeVarchar, Length: 100},
		},
	}

	// 2. 複数の異なるタプルを作成
	tuples := []*Tuple{
		{
			Values: []*Value{
				{ValueType: TypeInt32, Int: 1},
				{ValueType: TypeVarchar, Str: "Database System Concepts"},
			},
		},
		{
			Values: []*Value{
				{ValueType: TypeInt32, Int: 2},
				{ValueType: TypeVarchar, Str: "Go in Action"},
			},
		},
	}

	// 3. Phase 2 で作った Slotted Page に保存できるかテスト
	page := storage.NewPage(0)
	slotIDs := make([]uint16, len(tuples))

	for i, tuple := range tuples {
		data := tuple.Serialize(schema)
		slotID, err := page.AddTuple(data)
		if err != nil {
			t.Fatalf("Failed to add tuple to page [%d]: %v", i, err)
		}
		slotIDs[i] = slotID
	}

	// 4. Page から取り出してデシリアライズし、元通り復元できるか検証
	for i, expectedTuple := range tuples {
		slotID := slotIDs[i]
		data, err := page.GetTuple(slotID)
		if err != nil {
			t.Fatalf("Failed to get tuple from page slot %d: %v", slotID, err)
		}

		restoredTuple, _ := DeserializeTuple(data, schema)

		// Title (2番目のカラム) の検証
		expectedTitle := expectedTuple.Values[1].Str
		actualTitle := restoredTuple.Values[1].Str
		if actualTitle != expectedTitle {
			t.Errorf("Slot %d Title mismatch.\nExpected: %s\nGot:      %s",
				slotID, expectedTitle, actualTitle)
		}
	}
}