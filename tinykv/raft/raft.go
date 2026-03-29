package raft

import (
	"fmt"
	"math/rand"
)

// StateType 定义节点状态
type StateType uint64

const (
	StateFollower StateType = iota
	StateCandidate
	StateLeader
)

// Raft 结构体：分布式系统的核心
type Raft struct {
	id    uint64      // 节点 ID
	Term  uint64      // 当前任期
	Vote  uint64      // 给谁投了票
	state StateType   // 当前身份

	// 计时器相关
	electionTimeout  int // 选举超时阀值（随机化）
	heartbeatTimeout int // 心跳间隔阀值
	
	electionElapsed  int // 自上次收到心跳后经过的 Tick 数
	heartbeatElapsed int // 自上次发送心跳后经过的 Tick 数

	// 节点列表
	nodes []uint64
	
	// 选票计数器：用于记录谁给我投了票
	votes map[uint64]bool 
}

// NewRaft 初始化一个 Raft 节点
func NewRaft(id uint64, nodes []uint64) *Raft {
	return &Raft{
		id:               id,
		nodes:            nodes,
		state:            StateFollower,
		Term:             0,
		Vote:             0,
		electionTimeout:  15 + rand.Intn(15), // 随机化防止多个节点同时竞选
		heartbeatTimeout: 5,
		votes:            make(map[uint64]bool),
	}
}

// Tick 每被调用一次，代表时间流逝了一个单位
func (r *Raft) Tick() {
	if r.state == StateFollower || r.state == StateCandidate {
		r.electionElapsed++
		
		// 检查是否该发起竞选
		if r.electionElapsed >= r.electionTimeout {
			r.electionElapsed = 0
			r.becomeCandidate()
		}
	} else if r.state == StateLeader {
		// Leader 负责发心跳压制 Follower
		r.heartbeatElapsed++
		if r.heartbeatElapsed >= r.heartbeatTimeout {
			r.heartbeatElapsed = 0
			r.sendHeartbeat()
		}
	}
}

// becomeCandidate 变身为候选人
func (r *Raft) becomeCandidate() {
	r.state = StateCandidate
	r.Term++             
	r.Vote = r.id        // 首先给自己投一票
	
	// 重置选票记录
	r.votes = make(map[uint64]bool)
	r.votes[r.id] = true
	
	fmt.Printf("节点 %d 选举超时，变身为 Candidate，发起第 %d 任期大选\n", r.id, r.Term)
	
	// 💡 特殊情况：如果集群里只有我一个节点，直接变 Leader
	if len(r.nodes) == 1 {
		r.becomeLeader()
		return
	}

	// TODO: 发送 RequestVote 消息给其他节点（下一节任务）
}

// becomeLeader 变身为领导者
func (r *Raft) becomeLeader() {
	r.state = StateLeader
	fmt.Printf("🏆 节点 %d 在任期 %d 成功当选 Leader!\n", r.id, r.Term)
}

// sendHeartbeat 发送心跳
func (r *Raft) sendHeartbeat() {
	// 目前先打印，之后会通过网络发给其他节点
	fmt.Printf("节点 %d (Leader) 发送心跳包...\n", r.id)
}