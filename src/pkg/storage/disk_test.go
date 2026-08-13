package storage

import (
	"testing"
	"os"
)

func TestSerializeDeserializeUser(t *testing.T) {
	// 1. テスト用の元データを作成
	originalUser := &User{
		ID:       1,
		Username: "Alice",
		Email:    "alice@example.com",
	}

	// 2. シリアライズ (構造体 -> []byte)
	buf := SerializeUser(originalUser)

	// バッファサイズがレコードサイズになっているか確認
	if len(buf) != RecordSize {
		t.Errorf("Expected buffer length %d, got %d", RecordSize, len(buf))
	}

	// 3. デシリアライズ ([]byte -> 構造体)
	restoredUser := DeserializeUser(buf)

	// 4. 元のデータと復元したデータが完全に一致するか確認
	if restoredUser.ID != originalUser.ID {
		t.Errorf("Expected ID %d, got %d", originalUser.ID, restoredUser.ID)
	}
	if restoredUser.Username != originalUser.Username {
		t.Errorf("Expected Username %s, got %s", originalUser.Username, restoredUser.Username)
	}
	if restoredUser.Email != originalUser.Email {
		t.Errorf("Expected Email %s, got %s", originalUser.Email, restoredUser.Email)
	}
}

func TestDiskManager(t *testing.T) {
	// テスト用の一次ファイルを作成・最後にお掃除
	dbPath := "test_gostgresql.db"
	defer os.Remove(dbPath)

	dm, err := NewDiskManager(dbPath)
	if err != nil {
		t.Fatalf("Failed to create DiskManager: %v", err)
	}
	defer dm.Close()

	// 1. レコードの書き込み
	u1 := &User{ID: 1, Username: "Alice", Email: "alice@example.com"}
	u2 := &User{ID: 2, Username: "Bob", Email: "bob@example.com"}

	dm.WriteRecord(SerializeUser(u1))
	dm.WriteRecord(SerializeUser(u2))

	// 2. 1番目のレコード（Bob）を読み出して正しく復元できるか確認
	buf, err := dm.ReadRecord(1) // 0始まりなので index 1 は Bob
	if err != nil {
		t.Fatalf("Failed to read record: %v", err)
	}

	restoredBob := DeserializeUser(buf)
	if restoredBob.Username != "Bob" {
		t.Errorf("Expected Bob, got %s", restoredBob.Username)
	}
}