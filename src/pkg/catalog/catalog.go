package catalog

import (
	"GostgreSQL/pkg/storage"
	"errors"
)

var (
	ErrTableExists   = errors.New("table already exists")
	ErrTableNotFound = errors.New("table not found")
)

type TableMetadata struct {
	Name        string
	Schema      *Schema
	FirstPageID storage.PageID
}

type Catalog struct {
	bpm    *storage.BufferPoolManager
	tables map[string]*TableMetadata
}

// カタログの初期化処理
func NewCatalog(bpm *storage.BufferPoolManager) *Catalog {
	tables := make(map[string]*TableMetadata)
	return &Catalog{
		bpm: bpm,
		tables: tables,
	}
}

// 新しいテーブルの作成
func (c *Catalog) CreateTable(tableName string, schema *Schema) (*TableMetadata, error) {
	if _, exists := c.tables[tableName]; exists {
		return nil, ErrTableExists
	}

	page, err := c.bpm.NewPage()
	if err != nil {
		return nil, err
	}

	tableMetadata := &TableMetadata{
		Name: tableName,
		Schema: schema,
		FirstPageID: page.ID,
	}
	c.tables[tableName] = tableMetadata

	return tableMetadata, nil
}

// テーブルの検索
func (c *Catalog) GetTable(tableName string) (*TableMetadata, error) {
	 if table, exists := c.tables[tableName]; exists {
		return table, nil
	 }

	 return nil, ErrTableNotFound
}