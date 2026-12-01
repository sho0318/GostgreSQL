package storage

import (
	"bytes"
	"testing"
)

func TestSlottedPage_AddAndGetTuple(t *testing.T) {
	// 1. 新しいページの初期化 (PageID: 0)
	page := NewPage(0)

	// テスト用の可変長データ（長さや内容が異なるデータ）
	testData := [][]byte{
		[]byte("Hello, Gostgresql!"),
		[]byte("Slotted page architecture test."),
		[]byte("Short"),
		[]byte("A slightly longer text data to ensure variable length handling works properly."),
	}

	slotIDs := make([]uint16, len(testData))

	// 2. データの追加 (AddTuple)
	for i, data := range testData {
		slotID, err := page.AddTuple(data)
		if err != nil {
			t.Fatalf("Failed to add tuple [%d]: %v", i, err)
		}
		slotIDs[i] = slotID
	}

	// 3. データの検証 (GetTuple)
	for i, expected := range testData {
		slotID := slotIDs[i]
		actual, err := page.GetTuple(slotID)
		if err != nil {
			t.Fatalf("Failed to get tuple for slot %d: %v", slotID, err)
		}

		if !bytes.Equal(actual, expected) {
			t.Errorf("Data mismatch for slot %d.\nExpected: %s\nGot:      %s", slotID, string(expected), string(actual))
		}
	}
}

func TestSlottedPage_OutOfRange(t *testing.T) {
	page := NewPage(0)

	// 存在しないスロットID（範囲外）の指定時にエラーになるか
	_, err := page.GetTuple(0)
	if err == nil {
		t.Error("Expected error for out-of-range slot ID, got nil")
	}
}

func TestSlottedPage_FullPage(t *testing.T) {
	page := NewPage(0)

	// 4KBの空き領域（ヘッダー4バイトを除くので実質4092バイト）を超える巨大データを用意
	hugeData := make([]byte, PageSize)

	_, err := page.AddTuple(hugeData)
	if err == nil {
		t.Error("Expected error when adding data that exceeds page capacity, got nil")
	}
}

func TestSlottedPage_RejectsOversizedTuple(t *testing.T) {
    page := NewPage(0)
    before := page.Data

    _, err := page.AddTuple(make([]byte, 65536))
    if err != ErrPageFull {
        t.Fatalf("AddTuple error = %v, want ErrPageFull", err)
    }
    if page.Data != before {
        t.Error("page changed after rejected insert")
    }
}

func TestSlottedPage_NextPage(t *testing.T) {
    tests := []struct {
        name string
        id   PageID
    }{
        {"page ID 0", 0},
        {"nonzero page ID", 0x12345678},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            page := NewPage(5)

            if page.GetHeader().HasNextPage {
                t.Fatal("new page should not have a next page")
            }

            header := page.GetHeader()
            header.HasNextPage = true
            header.NextPageID = tt.id
            page.SetHeader(header)

            got := page.GetHeader()
            if !got.HasNextPage || got.NextPageID != tt.id {
                t.Fatalf("next page = (%v, %d), want (true, %d)",
                    got.HasNextPage, got.NextPageID, tt.id)
            }

            if _, err := page.AddTuple([]byte("hello")); err != nil {
                t.Fatal(err)
            }

            got = page.GetHeader()
            if !got.HasNextPage || got.NextPageID != tt.id {
                t.Fatalf("next page changed after insert: %+v", got)
            }

            got.HasNextPage = false
            page.SetHeader(got)
            if page.GetHeader().HasNextPage {
                t.Fatal("next page flag should be cleared")
            }
        })
    }
}