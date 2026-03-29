package engine

// Indexer 内存索引的接口（方便以后扩展，比如换成 BTree 索引）
type Indexer interface {
	Put(key string, offset int64)
	Get(key string) (int64, bool)
}

// MemoryIndex 基础的 Map 实现
type MemoryIndex struct {
	table map[string]int64
}

func NewMemoryIndex() *MemoryIndex {
	return &MemoryIndex{
		table: make(map[string]int64),
	}
}

func (m *MemoryIndex) Put(key string, offset int64) {
	m.table[key] = offset
}

func (m *MemoryIndex) Get(key string) (int64, bool) {
	off, ok := m.table[key]
	return off, ok
}