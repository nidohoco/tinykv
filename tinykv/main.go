package main

import (
	"fmt"
	"time"
	"tinykv/engine" // 确保与 go.mod 一致
	"tinykv/raft"   // 确保与 go.mod 一致
)

func main() {
	// --- 第一部分：测试存储引擎 ---
	fmt.Println("--- 1. 测试单机引擎 ---")
	db, err := engine.Open("test.dat")
	if err != nil {
		fmt.Println("数据库打开失败:", err)
		return
	}

	db.Put("hello", "world")
	val, _ := db.Get("hello")
	fmt.Printf("🎉 引擎运行成功！取回的数据是: %s\n", val)
	fmt.Println()

	// --- 第二部分：测试 Raft 选举 ---
	fmt.Println("--- 2. 测试 Raft 选举 ---")
	// 创建一个单节点集群（ID 为 1）
	r := raft.NewRaft(1, []uint64{1})

	// 模拟 5 秒钟的时钟跳动
	for i := 0; i < 50; i++ {
		r.Tick()
		time.Sleep(100 * time.Millisecond) // 每 0.1 秒跳动一次
	}
	
	fmt.Println("--- 模拟结束 ---")
}