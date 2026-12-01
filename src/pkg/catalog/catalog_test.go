package catalog

import (
	"os"
	"testing"

	"GostgreSQL/pkg/storage" // ご自身のモジュール名に合わせてパスを調整してください
)

func TestCatalog_CreateTableAndGetTable(t *testing.T) {
	dbPath := "test_catalog.db"
	defer os.Remove(dbPath)

	dm, err := storage.NewDiskManager(dbPath)
	if err != nil {
		t.Fatalf("Failed to create DiskManager: %v", err)
	}
	defer dm.Close()

	bpm := storage.NewBufferPoolManager(10, dm)
	cat := NewCatalog(bpm)

	// 1. スキーマの定義
	schema := &Schema{
		Columns: []*Column{
			{Name: "id", ValueType: TypeInt32, Length: 4},
			{Name: "name", ValueType: TypeVarchar, Length: 255},
		},
	}

	// 2. テーブルの作成 (CreateTable)
	meta, err := cat.CreateTable("users", schema)
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	if meta.Name != "users" {
		t.Errorf("Expected table name 'users', got '%s'", meta.Name)
	}

	// 3. 作成したテーブルの取得 (GetTable)
	fetchedMeta, err := cat.GetTable("users")
	if err != nil {
		t.Fatalf("Failed to get table: %v", err)
	}

	if fetchedMeta.Name != meta.Name {
		t.Errorf("Fetched table name mismatch. Expected: %s, Got: %s", meta.Name, fetchedMeta.Name)
	}

	if fetchedMeta.FirstPageID != meta.FirstPageID {
		t.Errorf("FirstPageID mismatch. Expected: %d, Got: %d", meta.FirstPageID, fetchedMeta.FirstPageID)
	}

	// 4. 重複作成のエラーハンドリング検証
	_, err = cat.CreateTable("users", schema)
	if err != ErrTableExists {
		t.Errorf("Expected ErrTableExists when creating duplicate table, got: %v", err)
	}

	// 5. 存在しないテーブル取得のエラーハンドリング検証
	_, err = cat.GetTable("non_existent_table")
	if err != ErrTableNotFound {
		t.Errorf("Expected ErrTableNotFound for non-existent table, got: %v", err)
	}
}