package engine

import (
	"encoding/binary"
	"os"
)

// Entry 代表磁盘上的一条记录
type Entry struct {
	Key   []byte
	Value []byte
}

// Encode 把数据转换成二进制字节流
// 格式：[4字节Key长度][4字节Value长度][Key内容][Value内容]
func (e *Entry) Encode() []byte {
	header := make([]byte, 8)
	binary.LittleEndian.PutUint32(header[0:4], uint32(len(e.Key)))
	binary.LittleEndian.PutUint32(header[4:8], uint32(len(e.Value)))

	// 合并：Header + Key + Value
	buf := append(header, e.Key...)
	buf = append(buf, e.Value...)
	return buf
}

// Decode 从文件句柄的当前位置解析出一个 Entry
// 供 loadIndex 启动时顺序扫描使用
func Decode(f *os.File) (*Entry, int64, error) {
	header := make([]byte, 8)
	// 1. 读取 8 字节 Header
	_, err := f.Read(header)
	if err != nil {
		return nil, 0, err // 读取到文件末尾会返回 io.EOF
	}

	keyLen := binary.LittleEndian.Uint32(header[0:4])
	valLen := binary.LittleEndian.Uint32(header[4:8])

	key := make([]byte, keyLen)
	val := make([]byte, valLen)

	// 2. 顺序读取真正的 Key 和 Value 内容
	// 注意：这里必须用 f.Read 顺序读，才能让指针向后移动
	if _, err := f.Read(key); err != nil {
		return nil, 0, err
	}
	if _, err := f.Read(val); err != nil {
		return nil, 0, err
	}

	// 返回构造好的 Entry 和总长度 (8 + KeyLen + ValLen)
	return &Entry{Key: key, Value: val}, int64(8 + keyLen + valLen), nil
}