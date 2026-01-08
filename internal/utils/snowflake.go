package utils

import (
	"fmt"
	"sync"

	"github.com/bwmarrin/snowflake"
)

var (
	once    sync.Once
	node    *snowflake.Node
	initErr error
)

// InitSnowflake 初始化雪花算法节点
func InitSnowflake(nodeID int64) error {
	once.Do(func() {
		var err error
		node, err = snowflake.NewNode(nodeID)
		if err != nil {
			initErr = fmt.Errorf("init snowflake failed: %w", err)
		}
	})
	return initErr
}

// GenerateID 生成雪花ID
func GenerateID() int64 {
	if err := InitSnowflake(1); err != nil {
		panic(err)
	}
	if node == nil {
		panic("snowflake node not initialized, call InitSnowflake first")
	}
	return node.Generate().Int64()
}
