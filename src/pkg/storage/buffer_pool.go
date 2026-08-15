package storage

import (
	"errors"
)

var (
	ErrPagePinned = errors.New("cannot evict page: all pages are pinned")
	ErrPageNotFound = errors.New("page not found in buffer pool")
)

type FrameID int

type Frame struct {
	page     *Page
	pinCount int
	isDirty  bool
}

type BufferPoolManager struct {
	diskManager  *DiskManager
	pageTable    map[PageID]FrameID
	frames       []*Frame
	freeFrameIDs []FrameID
	poolSize     int
}

// バッファプールマネージャーを初期化
func NewBufferPoolManager(poolSize int, dm *DiskManager) *BufferPoolManager {
	frames := make([]*Frame, poolSize)
	var freeFrameIDs []FrameID

	for i := 0; i < poolSize; i++ {
		frames[i] = &Frame{}
		freeFrameIDs = append(freeFrameIDs, FrameID(i))
	}

	return &BufferPoolManager{
		diskManager: dm,
		pageTable: make(map[PageID]FrameID),
		frames: frames,
		freeFrameIDs: freeFrameIDs,
		poolSize: poolSize,
	}
}

// ページの取得
func (bpm *BufferPoolManager) FetchPage(pageID PageID) (*Page, error) {
	// キャッシュに存在する場合はキャッシュから返す
	if frameId, exists := bpm.pageTable[pageID]; exists {
		frame := bpm.frames[frameId]
		frame.pinCount++
		return frame.page, nil
	}

	// キャッシュに存在しない場合はディスクから読み込む
	page, err := bpm.diskManager.ReadPage(pageID)
	if err != nil {
		return nil, err
	}

	frame := &Frame{
		page: page,
		pinCount: 1,
		isDirty: false,
	}
	
	// 空きFrameがある場合は、そのまま配置する
	if 0 < len(bpm.freeFrameIDs) {
		freeFrameID := bpm.freeFrameIDs[0]
		bpm.freeFrameIDs = bpm.freeFrameIDs[1:]

		bpm.frames[freeFrameID] = frame
		bpm.pageTable[pageID] = freeFrameID

		return page, nil
	}

	if err := bpm.EvictFrame(page.ID, frame); err != nil {
		return nil, err
	}

	return page, nil
}

// pinCount == 0 のページを追い出し入れ替える
func (bpm *BufferPoolManager) EvictFrame(pageID PageID, frame *Frame) error {
	removeFrameID, err := bpm.GetCanRemoveFrame()
	if err != nil {
		return err
	}

	removeFrame := bpm.frames[removeFrameID]

	bpm.FlushPage(removeFrame.page.ID)
	bpm.frames[removeFrameID] = frame
	bpm.pageTable[pageID] = removeFrameID
	delete(bpm.pageTable, removeFrame.page.ID)

	return nil
}

// 置き換え可能なフレームのIDを取得する
// 存在しない場合はエラーを返す
func (bpm *BufferPoolManager) GetCanRemoveFrame() (FrameID, error) {
	for removeFrameID, frame := range bpm.frames {
		if frame.pinCount == 0 {
			return FrameID(removeFrameID), nil
		}
	}
	return FrameID(0), ErrPagePinned
}

// ページを使い終わったときの解放処理
func (bpm *BufferPoolManager) UnpinPage(pageID PageID, isDirty bool) error {
	frame, err := bpm.getFrameByPageID(pageID)
	if err != nil {
		return err
	}

	frame.pinCount--
	frame.isDirty = frame.isDirty || isDirty

	return nil
}


// ディスクへの書き出し
func (bpm *BufferPoolManager) FlushPage(pageID PageID) error {
	frame, err := bpm.getFrameByPageID(pageID)
	if err != nil {
		return err
	}

	if frame.isDirty {
		bpm.diskManager.WritePage(frame.page)
	}

	frame.isDirty = false

	return nil
}

func (bpm *BufferPoolManager) getFrameByPageID(pageID PageID) (*Frame, error) {
	if _, exists := bpm.pageTable[pageID]; !exists {
		return nil, ErrPageNotFound
	}

	frameID := bpm.pageTable[pageID]
	frame := bpm.frames[frameID]

	return frame, nil
}