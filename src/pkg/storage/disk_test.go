package storage

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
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

func TestAllocateDifferentPages(t *testing.T) {
	dbPath := "test_gostgresql.db"
	defer os.Remove(dbPath)

	dm, err := NewDiskManager(dbPath)
	if err != nil {
		t.Fatalf("Failed to create DiskManager: %v", err)
	}
	defer dm.Close()

	bpm := NewBufferPoolManager(2, dm)

	page1, err := bpm.NewPage()
	if err != nil {
		t.Fatalf("Failed to create first page: %v", err)
	}

	page2, err := bpm.NewPage()
	if err != nil {
		t.Fatalf("Failed to create second page: %v", err)
	}

	if page1.ID == page2.ID {
		t.Errorf("PageIDs are duplicated: %d", page1.ID)
	}
}

func TestAllocatePageBeyondInt16(t *testing.T) {
    dm, err := NewDiskManager(filepath.Join(t.TempDir(), "test.db"))
    if err != nil {
        t.Fatal(err)
    }
    defer dm.Close()

    for want := 0; want <= 32768; want++ {
        got, err := dm.AllocatePage()
        if err != nil {
            t.Fatalf("AllocatePage(%d): %v", want, err)
        }
        if got != PageID(want) {
            t.Fatalf("PageID = %d, want %d", got, want)
        }
    }
}

func TestAllocatePageAfterReopen(t *testing.T) {
    path := filepath.Join(t.TempDir(), "test.db")

    dm, err := NewDiskManager(path)
    if err != nil {
        t.Fatal(err)
    }
    defer dm.Close()

    id, err := dm.AllocatePage()
    if err != nil {
        t.Fatal(err)
    }
    if err := dm.WritePage(NewPage(id)); err != nil {
        t.Fatal(err)
    }
    if err := dm.Close(); err != nil {
        t.Fatal(err)
    }

    reopened, err := NewDiskManager(path)
    if err != nil {
        t.Fatal(err)
    }
    defer reopened.Close()

    nextID, err := reopened.AllocatePage()
    if err != nil {
        t.Fatal(err)
    }
    if nextID != id+1 {
        t.Errorf("PageID = %d, want %d", nextID, id+1)
    }
}

func TestAllocatePageOverflow(t *testing.T) {
    dm, err := NewDiskManager(filepath.Join(t.TempDir(), "test.db"))
    if err != nil {
        t.Fatal(err)
    }
    defer dm.Close()

    // 境界まで大量に割り当てず、直接カウンターを設定する。
    dm.nextAllocatePageID = math.MaxUint32

    id, err := dm.AllocatePage()
    if err != nil || id != PageID(math.MaxUint32) {
        t.Fatalf("last PageID = %d, error = %v", id, err)
    }

    _, err = dm.AllocatePage()
    if !errors.Is(err, ErrOverflowPageId) {
        t.Fatalf("error = %v, want ErrOverflowPageId", err)
    }
}