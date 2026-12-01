# Go言語による自作RDBMS学習・設計計画書（最新版）

本ドキュメントは、Go言語を用いてリレーショナルデータベース管理システム（RDBMS）の内部仕組みを段階的にハンズオン形式で深く理解していくための最新学習・設計計画書です。

---

## ⚠️ 最重要方針（ハンズオン＆ディープダイブ）

- **完全なコードの自動生成・一括記述は行いません。**
- 目的は「RDBMSの内部アルゴリズムやデータ構造をひとつずつ噛み砕いて自力で実装・理解すること」です。
- AIの役割：
  1. 仕様・インターフェース・要件の提示（ユーザーのリクエストに応じてヒントは最小限に調整）
  2. 実装コードのレビューおよびバグ／境界値テストの解説
  3. テストコードの提示と検証サポート

---

## 1. 最新の学習進捗ステータス

* **言語 / モジュール名**: Go (1.22+) / `GostgreSQL` (`gostgresql`)
* **現在のステータス**: **Phase 4（抽象化・カタログ・実行エンジン）進行中**
  * **Phase 1 (完了)**: 最小単一ファイルI/O
  * **Phase 2 (完了)**: 4KB固定長 `Page`（Slotted Page構造） & `BufferPoolManager`（Fetch/Unpin/Flush/Evict/PinCount管理）
  * **Phase 4-1 (完了)**: カラム・型システム（`Value`, `Column`, `Schema`）および `Tuple` の可変長シリアライズ／デシリアライズ
  * **Phase 4-2 (完了)**: `Catalog`（テーブル名・`Schema`・`FirstPageID` を管理するメタデータ機構）
  * **Phase 4-3 (次回)**: `TableHeap` & `RID`（マルチページに跨る `InsertTuple` / `SelectAll` 走査の実装）

---

## 2. 実装済みパッケージ構造（Project Structure）

```text
GostgreSQL/
├── pkg/
│   ├── storage/         # 【ストレージレイヤー】
│   │   ├── disk.go      # DiskManager (ReadPage / WritePage: 4KB I/O)
│   │   ├── page.go      # Slotted Page (ヘッダー、スロット配列、Get/SetTuple)
│   │   ├── page_test.go
│   │   ├── buffer_pool.go # BufferPoolManager (Frame, PageTable, PinCount, Eviction)
│   │   └── buffer_pool_test.go
│   └── catalog/         # 【カタログ・データ表現レイヤー】
│       ├── tuple.go     # TypeID, Value, Column, Schema, Tuple (Serialize/Deserialize)
│       ├── tuple_test.go
│       ├── catalog.go   # TableMetadata, Catalog (CreateTable, GetTable)
│       └── catalog_test.go

```

---

## 3. 実装・学習ロードマップ（全6フェーズ最新版）

当初の計画に「Phase 4: データ抽象化＆カタログ」をストレージと実行エンジンの繋ぎ込みとして明確に組み込みました。

| フェーズ | テーマ | 状態 | 理解・実装した核心概念 |
| --- | --- | --- | --- |
| **Phase 1** | **単一ファイルI/O** | **済** | バイナリエンコーディング、ディスク直接読み書き |
| **Phase 2** | **ページ構造 & バッファプール** | **済** | Slotted Pageヘッダー設計、可変長スロット管理、BufferPoolManager（PinCount, Dirty, Evict, Flush） |
| **Phase 4-1** | **型システム & タプル抽象化** | **済** | `Value`, `Column`, `Schema`, `Tuple` の可変長バイト列化（Serialize/Deserialize） |
| **Phase 4-2** | **カタログマネージャー** | **済** | `TableMetadata`, `Catalog`（テーブル名、スキーマ、`FirstPageID` のメモリ管理） |
| **Phase 4-3** | **マルチページ走査 (TableHeap)** | **次回** | `RID` (PageID+SlotID)、複数ページに跨る `InsertTuple` と全件走査（Table Scan） |
| **Phase 3** | **B+ Tree インデックス** | 未 | 内部ノード/リーフノード、$O(\log N)$ 探索、ノード分割（Split）、RID参照 |
| **Phase 5** | **Volcano実行エンジン & SQL** | 未 | Lexer/Parser, Volcano Iterator (`Init`/`Next`/`Close`), SeqScan/Filter |
| **Phase 6** | **WAL & トランザクション** | 未 | Write-Ahead Logging (WAL), ARIES復元, 2PL（二相ロック） |

---

## 4. 学習進捗チェックリスト

* [x] **Phase 1: バイナリ保存の理解**
* [x] **Phase 2: Slotted Page & バッファプールの実装**
* [x] 4KB固定長Slotted Pageの可変長データ詰め込み・復元
* [x] BufferPoolManagerによるキャッシュ制御とDirtyページの自動Flush / Eviction


* [x] **Phase 4-1: タプルの抽象化**
* [x] 固定長（`Int32`）および可変長（`Varchar`）のバイトエンコード／デコード
* [x] シリアライズされた `Tuple` の Slotted Page への保存・復元


* [x] **Phase 4-2: カタログ管理**
* [x] テーブル定義（`Schema`）と初期ページ（`FirstPageID`）の対応付け


* [ ] **Phase 4-3: TableHeap の実装（次）**
* [x] ページ跨ぎのタプル追加と `RID` の発行
* [ ] 全件走査（Table Scan）


* [ ] **Phase 3: B+ Tree インデックスの実装**
* [ ] **Phase 5: Volcano型 実行エンジンの実装**
* [ ] **Phase 6: WAL & トランザクションの実装**

---

## 5. AI引き継ぎ用プロンプト

```text
Go言語で自作RDBMS（GostgreSQL）を構築するプロジェクトを進めています。

【基本方針】
・コードの一括全自動生成は望みません。ハンズオン形式で仕様・課題を提示してください。
・ユーザーの要望に合わせて「ヒントは最小限」で進行します。

【現在の進捗】
・Phase 2（Slotted Page & BufferPoolManager）完了
・Phase 4-1（Value/Column/Schema/Tuple の Serialize/Deserialize）完了
・Phase 4-2（Catalog / TableMetadata によるテーブル作成・管理）完了
・次回のテーマ: Phase 4-3「TableHeap (RID / ページ跨ぎのInsertTuple / SelectAll)」

設計書に沿って、Phase 4-3 の実装を進めてください。
```