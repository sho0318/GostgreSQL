package storage

import (
	"encoding/binary"
	"errors"
)

const (
	PageSize = 4096
	PageHeaderSize = 9
	PageSlotSize = 4
)

var (
	ErrPageFull = errors.New("page has not enough space for tuple")
	ErrInvalidIndex = errors.New("index is invalid")
)

type PageID uint32

type Page struct {
	ID   PageID
	Data [PageSize]byte
}

type PageHeader struct {
	NumSlots         uint16
	FreeSpacePointer uint16
	HasNextPage      bool
	NextPageID       PageID
}

type Slot struct {
	Offset uint16
	Length uint16
}

// 新しいページを初期化
func NewPage(id PageID) *Page {
	page := &Page{
		ID: id,
	}
	page.SetHeader(PageHeader{
		NumSlots: 0,
		FreeSpacePointer: PageSize,
		HasNextPage: false,
		NextPageID: 0,
	})
	return page
}

// 任意のデータをページに追加する
func (p *Page) AddTuple(data []byte) (uint16, error) {
	header := p.GetHeader()

	usedSize := PageHeaderSize + header.NumSlots * PageSlotSize + PageSize - header.FreeSpacePointer
	freeSpaceSize := uint16(PageSize - usedSize)
	needSpaceSize := PageSlotSize + len(data)

	if int(freeSpaceSize) < needSpaceSize {
		return 0, ErrPageFull
	}

	// スロットを追加
	newPointer := header.FreeSpacePointer - uint16(len(data))
	slotId := header.NumSlots
	slot := Slot{
		Offset: newPointer,
		Length: uint16(len(data)),
	}
	p.SetSlot(slotId, slot)

	// データ追加
	p.SetData(slot, data)

	// ヘッダー更新
	header.NumSlots++
	header.FreeSpacePointer = newPointer
	p.SetHeader(header)

	return slotId, nil
}

func (p *Page) GetTuple(slotId uint16) ([]byte, error) {
	header := p.GetHeader()

	if header.NumSlots <= slotId {
		return nil, ErrInvalidIndex
	}

	slot := p.GetSlot(slotId)
	data := p.GetData(slot)

	return data, nil
}


func (p *Page) GetHeader() PageHeader {
	hasNextPage := false
	if p.Data[4] == 1 {
		hasNextPage = true
	}

	return PageHeader{
		NumSlots: binary.BigEndian.Uint16(p.Data[0:2]),
		FreeSpacePointer: binary.BigEndian.Uint16(p.Data[2:4]),
		HasNextPage: hasNextPage,
		NextPageID: PageID(binary.BigEndian.Uint32(p.Data[5:9])),
	}
}

func (p *Page) SetHeader(h PageHeader) {
	binary.BigEndian.PutUint16(p.Data[0:2], h.NumSlots)
	binary.BigEndian.PutUint16(p.Data[2:4], h.FreeSpacePointer)
	hasNextPage := byte(0)
	if h.HasNextPage {
		hasNextPage = 1
	}
	p.Data[4] = hasNextPage
	binary.BigEndian.PutUint32(p.Data[5:9], uint32(h.NextPageID))
}

func (p *Page) GetSlot(slotID uint16) Slot {
	offset := PageHeaderSize + slotID * PageSlotSize
	return Slot{
		Offset: binary.BigEndian.Uint16(p.Data[offset:offset+2]),
		Length: binary.BigEndian.Uint16(p.Data[offset+2:offset+4]),
	}
}

func (p *Page) SetSlot(slotID uint16, slot Slot) {
	offset := PageHeaderSize + slotID * PageSlotSize
	binary.BigEndian.PutUint16(p.Data[offset:offset+2], slot.Offset)
	binary.BigEndian.PutUint16(p.Data[offset+2:offset+4], slot.Length)
}

func (p *Page) GetData(slot Slot) []byte {
	data := make([]byte, slot.Length)
	copy(data, p.Data[slot.Offset:slot.Offset+slot.Length])
	return data
}

func (p *Page) SetData(slot Slot, data []byte) {
	copy(p.Data[slot.Offset:slot.Offset+slot.Length], data)
}