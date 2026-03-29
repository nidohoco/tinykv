package engine

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sync"
)

// Bitcask 存储引擎结构体
type Bitcask struct {
	file  *os.File
	index *MemoryIndex // 对应 index.go 中的结构
	mu    sync.RWMutex
}

// Open 开启数据库实例
func Open(path string) (*Bitcask, error) {
	// os.O_APPEND 保证每次写入都在文件末尾
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	db := &Bitcask{
		file:  f,
		index: NewMemoryIndex(), // 确保 index.go 里有这个函数
	}

	// ✨ 启动时扫描文件，重建索引
	if err := db.loadIndex(); err != nil {
		return nil, err
	}

	return db, nil // ✅ 修正：返回两个值
}

// loadIndex 核心逻辑：扫描数据文件，重建内存索引
func (db *Bitcask) loadIndex() error {
	// 1. 把文件指针拨回到开头 (Offset 0)
	offset, _ := db.file.Seek(0, io.SeekStart)

	for {
		// 记录当前这条记录在磁盘的起始位置
		currentOffset := offset

		// 2. 调用 Decode 解析数据
		entry, size, err := Decode(db.file)
		if err == io.EOF {
			break // 正常读完，跳出循环
		}
		if err != nil {
			return err
		}

		// 3. 填入内存索引。使用你原本定义的 db.index.Put
		db.index.Put(string(entry.Key), currentOffset)
		
		// 4. 累加偏移量，更新下一次读取的起点
		offset += size
	}
	return nil
}

// Put 写入一个键值对
func (db *Bitcask) Put(key, value string) error {
	entry := &Entry{
		Key:   []byte(key),
		Value: []byte(value),
	}
	
	db.mu.Lock()
	defer db.mu.Unlock()

	// 获取当前文件末尾的偏移量，作为索引
	offset, _ := db.file.Seek(0, io.SeekEnd) 
	
	_, err := db.file.Write(entry.Encode())
	if err != nil {
		return err
	}

	db.index.Put(key, offset)
	return nil
}

// Get 根据键读取值
func (db *Bitcask) Get(key string) (string, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// 1. 从内存中找到 offset
	offset, ok := db.index.Get(key)
	if !ok {
		return "", fmt.Errorf("key not found")
	}

	// 2. 读取 Header (8字节)
	headerBuf := make([]byte, 8)
	_, err := db.file.ReadAt(headerBuf, offset)
	if err != nil {
		return "", err
	}

	// 3. 解析长度
	keyLen := binary.LittleEndian.Uint32(headerBuf[0:4])
	valLen := binary.LittleEndian.Uint32(headerBuf[4:8])

	// 4. 计算 Value 的位置并读取
	valueOffset := offset + 8 + int64(keyLen)
	valueBuf := make([]byte, valLen)
	_, err = db.file.ReadAt(valueBuf, valueOffset)
	if err != nil {
		return "", err
	}

	return string(valueBuf), nil
}