package storage

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"testing"
)

func newTestTableHeap(t *testing.T) (*TableHeap, *BufferPoolManager) {
	t.Helper()

	dm, err := NewDiskManager(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("NewDiskManager: %v", err)
	}
	t.Cleanup(func() {
		if err := dm.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})

	bpm := NewBufferPoolManager(1, dm)
	page, err := bpm.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}

	// 初期ページを保存してDirty状態を解除する。
	if err := bpm.FlushPage(page.ID); err != nil {
		t.Fatalf("FlushPage: %v", err)
	}

	return NewTableHeap(bpm, page.ID), bpm
}

func TestTableHeapInsertTuple(t *testing.T) {
	heap, bpm := newTestTableHeap(t)
	inputs := [][]byte{[]byte("Alice"), []byte("Bob")}
	rids := make([]*RID, 0, len(inputs))

	for _, input := range inputs {
		rid, err := heap.InsertTuple(input)
		if err != nil {
			t.Fatalf("InsertTuple(%q): %v", input, err)
		}
		if rid == nil {
			t.Fatal("InsertTuple returned nil RID")
		}
		if rid.PageID != heap.FirstPageID {
			t.Fatalf("PageID = %d, want %d", rid.PageID, heap.FirstPageID)
		}
		rids = append(rids, rid)
	}

	if rids[0].SlotID == rids[1].SlotID {
		t.Fatalf("inserted tuples have the same SlotID: %d", rids[0].SlotID)
	}

	// プールサイズは1なので、別ページを取得すると元のページが追い出される。
	other, err := bpm.FetchPage(heap.FirstPageID + 1)
	if err != nil {
		t.Fatalf("FetchPage for eviction: %v", err)
	}
	if err := bpm.UnpinPage(other.ID, false); err != nil {
		t.Fatalf("UnpinPage: %v", err)
	}

	page, err := bpm.FetchPage(heap.FirstPageID)
	if err != nil {
		t.Fatalf("FetchPage after eviction: %v", err)
	}
	defer func() {
		if err := bpm.UnpinPage(page.ID, false); err != nil {
			t.Errorf("UnpinPage: %v", err)
		}
	}()

	for i, rid := range rids {
		got, err := page.GetTuple(rid.SlotID)
		if err != nil {
			t.Fatalf("GetTuple(%d): %v", rid.SlotID, err)
		}
		if !bytes.Equal(got, inputs[i]) {
			t.Errorf("GetTuple(%d) = %q, want %q", rid.SlotID, got, inputs[i])
		}
	}
}

func TestTableHeapInsertTupleNextPage(t *testing.T) {
	heap, bpm := newTestTableHeap(t)

	second, err := bpm.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	secondID := second.ID

	first, err := bpm.FetchPage(heap.FirstPageID)
	if err != nil {
		t.Fatalf("FetchPage first: %v", err)
	}

	header := first.GetHeader()
	header.HasNextPage = true
	header.NextPageID = secondID
	first.SetHeader(header)

	// 先頭ページを満杯にする。
	fullData := make([]byte, PageSize-PageHeaderSize-PageSlotSize)
	if _, err := first.AddTuple(fullData); err != nil {
		t.Fatalf("fill first page: %v", err)
	}
	if err := bpm.UnpinPage(first.ID, true); err != nil {
		t.Fatalf("UnpinPage first: %v", err)
	}

	input := []byte("second page")
	rid, err := heap.InsertTuple(input)
	if err != nil {
		t.Fatalf("InsertTuple: %v", err)
	}
	if rid == nil || rid.PageID != secondID {
		t.Fatalf("RID = %+v, want PageID %d", rid, secondID)
	}

	// プールサイズ1で先頭ページを取得し、挿入先がUnpinされたことを確認する。
	first, err = bpm.FetchPage(heap.FirstPageID)
	if err != nil {
		t.Fatalf("FetchPage first after insert: %v", err)
	}
	if err := bpm.UnpinPage(first.ID, false); err != nil {
		t.Fatalf("UnpinPage first: %v", err)
	}

	page, err := bpm.FetchPage(rid.PageID)
	if err != nil {
		t.Fatalf("FetchPage inserted tuple: %v", err)
	}
	defer bpm.UnpinPage(page.ID, false)

	got, err := page.GetTuple(rid.SlotID)
	if err != nil {
		t.Fatalf("GetTuple: %v", err)
	}
	if !bytes.Equal(got, input) {
		t.Errorf("GetTuple = %q, want %q", got, input)
	}
}

func TestTableHeapInsertTupleAutoExtend(t *testing.T) {
	heap, bpm := newTestTableHeap(t)

	fullData := bytes.Repeat([]byte("a"), PageSize-PageHeaderSize-PageSlotSize)
	firstRID, err := heap.InsertTuple(fullData)
	if err != nil {
		t.Fatalf("insert first tuple: %v", err)
	}
	if firstRID == nil || firstRID.PageID != heap.FirstPageID {
		t.Fatalf("first RID = %+v", firstRID)
	}

	input := []byte("second page")
	secondRID, err := heap.InsertTuple(input)
	if err != nil {
		t.Fatalf("insert into new page: %v", err)
	}
	if secondRID == nil || secondRID.PageID == firstRID.PageID {
		t.Fatalf("second RID = %+v; want a different page", secondRID)
	}

	// プールサイズ1なので、取得時にページの入れ替えが発生する。
	first, err := bpm.FetchPage(firstRID.PageID)
	if err != nil {
		t.Fatalf("fetch first page: %v", err)
	}
	header := first.GetHeader()
	firstData, err := first.GetTuple(firstRID.SlotID)
	if err != nil {
		t.Fatalf("get first tuple: %v", err)
	}
	if !header.HasNextPage || header.NextPageID != secondRID.PageID {
		t.Errorf("next page = (%v, %d), want (true, %d)",
			header.HasNextPage, header.NextPageID, secondRID.PageID)
	}
	if !bytes.Equal(firstData, fullData) {
		t.Error("first tuple changed")
	}
	if err := bpm.UnpinPage(first.ID, false); err != nil {
		t.Fatalf("unpin first page: %v", err)
	}

	second, err := bpm.FetchPage(secondRID.PageID)
	if err != nil {
		t.Fatalf("fetch second page: %v", err)
	}
	got, err := second.GetTuple(secondRID.SlotID)
	if err != nil {
		t.Fatalf("get second tuple: %v", err)
	}
	if !bytes.Equal(got, input) {
		t.Errorf("second tuple = %q, want %q", got, input)
	}
	if err := bpm.UnpinPage(second.ID, false); err != nil {
		t.Fatalf("unpin second page: %v", err)
	}
}

func TestTableHeapRejectsOversizedTuple(t *testing.T) {
	for _, size := range []int{PageSize - PageHeaderSize - PageSlotSize + 1, 65536} {
		t.Run(fmt.Sprintf("size_%d", size), func(t *testing.T) {
			heap, bpm := newTestTableHeap(t)

			page, err := bpm.FetchPage(heap.FirstPageID)
			if err != nil {
				t.Fatal(err)
			}
			before := page.Data
			if err := bpm.UnpinPage(page.ID, false); err != nil {
				t.Fatal(err)
			}

			// 未修正の実装がページを作り続けないようにする。
			bpm.diskManager.nextAllocatePageID = int64(math.MaxUint32) + 1

			rid, err := heap.InsertTuple(make([]byte, size))
			if !errors.Is(err, ErrTupleTooLarge) {
				t.Fatalf("error = %v, want ErrTupleTooLarge", err)
			}
			if rid != nil {
				t.Fatalf("RID = %+v, want nil", rid)
			}

			page, err = bpm.FetchPage(heap.FirstPageID)
			if err != nil {
				t.Fatal(err)
			}
			if page.Data != before {
				t.Error("page changed after rejected insert")
			}
			if err := bpm.UnpinPage(page.ID, false); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTableHeapSelectAll(t *testing.T) {
    maxTupleSize := PageSize - PageHeaderSize - PageSlotSize

    tests := []struct {
        name string
        rows [][]byte
    }{
        {
            name: "empty",
        },
        {
            name: "single page",
            rows: [][]byte{
                []byte("Alice"),
                {}, // 空データも1件として扱う。
                []byte("Bob"),
            },
        },
        {
            name: "multiple pages",
            rows: [][]byte{
                bytes.Repeat([]byte("a"), maxTupleSize),
                bytes.Repeat([]byte("b"), maxTupleSize),
                bytes.Repeat([]byte("c"), maxTupleSize),
            },
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            heap, bpm := newTestTableHeap(t)

            for i, row := range tt.rows {
                if _, err := heap.InsertTuple(row); err != nil {
                    t.Fatalf("InsertTuple(%d): %v", i, err)
                }
            }

            // 再走査でも同じ結果になることを確認する。
            for scan := 0; scan < 2; scan++ {
                got, err := heap.SelectAll()
                if err != nil {
                    t.Fatalf("SelectAll scan %d: %v", scan, err)
                }
                if len(got) != len(tt.rows) {
                    t.Fatalf("row count = %d, want %d",
                        len(got), len(tt.rows))
                }

                for i, want := range tt.rows {
                    if !bytes.Equal(got[i], want) {
                        t.Errorf("scan %d: row %d differs", scan, i)
                    }
                }
            }

            // プールサイズ1でも別ページを作れれば、
            // 走査した最後のページもUnpinされている。
            if _, err := bpm.NewPage(); err != nil {
                t.Fatalf("page not released after SelectAll: %v", err)
            }
        })
    }
}