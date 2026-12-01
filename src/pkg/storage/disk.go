package storage

import (
	"encoding/binary"
	"io"
	"math"
	"os"
	"errors"
)

var (
	ErrOverflowPageId = errors.New("page ID exceeds maximum value")
)

const (
	RecordSize = 293 // 4 + 1 + 32 + 1 + 255
)

type User struct {
	ID       uint32
	Username string
	Email    string
}

// User構造体を固定長のバイト列に変換する処理
func SerializeUser(user *User) []byte {
	buf := make([]byte, RecordSize)

	binary.BigEndian.PutUint32(buf[0:4], user.ID)

	buf[4] = byte(len(user.Username))
	copy(buf[5:37], []byte(user.Username))

	buf[37] = byte(len(user.Email))
	copy(buf[38:293], []byte(user.Email))

	return buf
}

// 固定長のバイト列からUser構造体を復元する処理
func DeserializeUser(buf []byte) *User {
	user := &User{}

	user.ID = binary.BigEndian.Uint32(buf[0:4])

	usernameLength := int(buf[4])
	user.Username = string(buf[5:5+usernameLength])

	emailLength := int(buf[37])
	user.Email = string(buf[38:38+emailLength])

	return user
}

type DiskManager struct {
	file *os.File
	nextAllocatePageID int64
}

// DiskManagerの初期化処理
func NewDiskManager(dbPath string) (*DiskManager, error) {
	file, err := os.OpenFile(dbPath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}

	info, err := file.Stat()
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}

	numPages := info.Size() / PageSize
	if info.Size()%PageSize != 0 {
		numPages++
	}
	if numPages > int64(math.MaxUint32)+1 {
		return nil, errors.Join(ErrOverflowPageId, file.Close())
	}

	dm := &DiskManager{
		file: file,
		nextAllocatePageID: int64(numPages),
	}
	return dm, nil
}

// DiskManagerの終了処理
func (dm *DiskManager) Close() error {
	return dm.file.Close()
}

// レコードの書き込み
func (dm *DiskManager) WriteRecord(buf []byte) error {
	_, err := dm.file.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	_, err = dm.file.Write(buf)
	return err
}

// レコードの読み出し
func (dm *DiskManager) ReadRecord(index int) ([]byte, error) {
	buf := make([]byte, RecordSize)

	offset := int64(index * RecordSize)
	_, err := dm.file.Seek(offset, 0)
	if err != nil {
		return nil, err
	}

	_, err = dm.file.Read(buf)
	if err != nil {
		return nil, err
	}

	return buf, nil
}

// レコード内の件数
func (dm *DiskManager) NumRecords() (int, error) {
	info, err := dm.file.Stat()
	if err != nil {
		return 0, err
	}
	return int(info.Size()/RecordSize), nil
}

// ページをディスクから読み込む
func (dm *DiskManager) ReadPage(pageID PageID) (*Page, error) {
	page := &Page{ID: pageID}

	offset := int64(pageID) * PageSize
	_, err := dm.file.Seek(offset, 0)
	if err != nil {
		return nil, err
	}

	_, err = dm.file.Read(page.Data[:])
	if err != nil && err != io.EOF {
		return nil, err
	}

	return page, nil
}

// ページをディスクに書き出す
func (dm *DiskManager) WritePage(page *Page) error {
	offset := int64(page.ID) * PageSize
	_, err := dm.file.Seek(offset, 0)
	if err != nil {
		return err
	}

	_, err = dm.file.Write(page.Data[:])
	return err
}

// 新規のページIDを割り当てる
func (dm *DiskManager) AllocatePage() (PageID, error) {
	pageID := dm.nextAllocatePageID

	if pageID > math.MaxUint32 {
		return 0, ErrOverflowPageId
	}

	dm.nextAllocatePageID += 1
	return PageID(pageID), nil
}