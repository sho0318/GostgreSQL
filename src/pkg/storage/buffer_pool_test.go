package storage

import (
	"os"
	"testing"
)

func TestBufferPoolManager(t *testing.T) {
	dbPath := "test_bpm.db"
	defer os.Remove(dbPath)

	dm, err := NewDiskManager(dbPath)
	if err != nil {
		t.Fatalf("Failed to create DiskManager: %v", err)
	}
	defer dm.Close()

	// プールサイズ 2（同時に2枚までキャッシュできる）で初期化
	bpm := NewBufferPoolManager(2, dm)

	// ----------------------------------------------------
	// 1. Fetch & Write (Page 0)
	// ----------------------------------------------------
	page0, err := bpm.FetchPage(0)
	if err != nil {
		t.Fatalf("FetchPage(0) failed: %v", err)
	}

	// Page 0 にデータを入れて Unpin (isDirty = true)
	copy(page0.Data[:], []byte("Page 0 Data"))
	bpm.UnpinPage(0, true)

	// ----------------------------------------------------
	// 2. Fetch & Write (Page 1) -> キャッシュ満杯へ
	// ----------------------------------------------------
	page1, err := bpm.FetchPage(1)
	if err != nil {
		t.Fatalf("FetchPage(1) failed: %v", err)
	}
	copy(page1.Data[:], []byte("Page 1 Data"))
	bpm.UnpinPage(1, true)

	// ----------------------------------------------------
	// 3. Eviction (Page 2 を取得するために Page 0 か 1 が追い出される)
	// ----------------------------------------------------
	page2, err := bpm.FetchPage(2)
	if err != nil {
		t.Fatalf("FetchPage(2) failed (Eviction should have happened): %v", err)
	}
	copy(page2.Data[:], []byte("Page 2 Data"))
	bpm.UnpinPage(2, true)

	// ----------------------------------------------------
	// 4. 再び Page 0 を呼び出す (ディスクから読み戻されるはず)
	// ----------------------------------------------------
	reFetchedPage0, err := bpm.FetchPage(0)
	if err != nil {
		t.Fatalf("Re-fetching Page(0) failed: %v", err)
	}

	if string(reFetchedPage0.Data[:11]) != "Page 0 Data" {
		t.Errorf("Expected 'Page 0 Data', got '%s'", string(reFetchedPage0.Data[:11]))
	}
	bpm.UnpinPage(0, false)
}

func TestBufferPoolManager_PinnedError(t *testing.T) {
	dbPath := "test_bpm_pinned.db"
	defer os.Remove(dbPath)

	dm, _ := NewDiskManager(dbPath)
	defer dm.Close()

	// プールサイズ 1
	bpm := NewBufferPoolManager(1, dm)

	// Page 0 を取得（pinCount = 1 のまま Unpin しない）
	_, err := bpm.FetchPage(0)
	if err != nil {
		t.Fatalf("FetchPage(0) failed: %v", err)
	}

	// 解放（Unpin）せずに Page 1 を取得しようとすると ErrPagePinned が返るはず
	_, err = bpm.FetchPage(1)
	if err == nil {
		t.Error("Expected error when fetching without unpinning, got nil")
	}
}