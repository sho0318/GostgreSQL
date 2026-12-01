package storage

import "errors"

var (
	ErrTupleTooLarge = errors.New("tuple exceeds maximum page capacity")
)

type RID struct {
	PageID PageID
	SlotID uint16
}

type TableHeap struct {
	bpm         *BufferPoolManager
	FirstPageID PageID
}

func NewTableHeap(bpm *BufferPoolManager, firstPageID PageID) *TableHeap {
	return &TableHeap{
		bpm:         bpm,
		FirstPageID: firstPageID,
	}
}

func (th *TableHeap) InsertTuple(data []byte) (*RID, error) {
	if len(data) > PageSize - PageHeaderSize - PageSlotSize {
		return nil, ErrTupleTooLarge
	}

	pageID := th.FirstPageID
	var page *Page
	var err error
	var slotId uint16
	for {
		page, err = th.bpm.FetchPage(pageID)
		if err != nil {
			return nil, err
		}

		slotId, err = page.AddTuple(data)
		if err == ErrPageFull {
			hasNextPage := page.GetHeader().HasNextPage
			nextPageId := page.GetHeader().NextPageID

			unpinErr := th.bpm.UnpinPage(pageID, false)
			if unpinErr != nil {
				return nil, errors.Join(err, unpinErr)
			}

			if hasNextPage {
				pageID = nextPageId
				continue
			}

			pageID, err = th.appendNewPage(pageID)
			if err != nil {
				return nil, err
			}
			continue
		}

		if err != nil {
			unpinErr := th.bpm.UnpinPage(pageID, false)
			if unpinErr != nil {
				err = errors.Join(err, unpinErr)
			}
			return nil, err
		}

		break
	}

	rid := &RID{
		PageID: page.ID,
		SlotID: slotId,
	}

	err = th.bpm.UnpinPage(rid.PageID, true)
	if err != nil {
		return nil, err
	}

	return rid, nil
}

func (th *TableHeap) appendNewPage(currentPageID PageID) (PageID, error) {
	newPage, err := th.bpm.NewPage()
	if err != nil {
		return 0, err
	}

	oldPage, err := th.bpm.FetchPage(currentPageID)
	if err != nil {
		return 0, err
	}

	header := oldPage.GetHeader()
	header.HasNextPage = true
	header.NextPageID = newPage.ID
	oldPage.SetHeader(header)

	if err := th.bpm.UnpinPage(oldPage.ID, true); err != nil {
		return 0, err
	}

	return newPage.ID, nil
}

func (th *TableHeap) SelectAll() ([][]byte, error) {
	var dataList [][]byte

	page, err := th.bpm.FetchPage(th.FirstPageID)
	if err != nil {
		return nil, err
	}

	for {
		numSlots := page.GetHeader().NumSlots
		for i := range numSlots {
			slot := page.GetSlot(i)
			data := page.GetData(slot)
			dataList = append(dataList, data)
		}

		hasNextPage := page.GetHeader().HasNextPage
		nextPageId := page.GetHeader().NextPageID

		err := th.bpm.UnpinPage(page.ID, false)
		if err != nil {
			return nil, err
		}

		if !hasNextPage {
			break
		}

		page, err = th.bpm.FetchPage(nextPageId)
		if err != nil {
			return nil, err
		}
	}

	return dataList, nil
}