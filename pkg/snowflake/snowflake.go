package snowflake

import (
	"errors"
	"sync"
	"time"
)

const (
	epoch          = int64(1609459200000) // 设置起始时间(时间戳/毫秒)：2021-01-01T00:00:00
	datacenterBits = 5                    // 数据中心占5bit
	workerBits     = 5                    // 机器标识占5bit
	sequenceBits   = 12                   // 序列号占12bit

	maxDatacenter = int64(-1 ^ (-1 << datacenterBits)) // 支持的最大数据中心数量 31
	maxWorker     = int64(-1 ^ (-1 << workerBits))     // 支持的最大机器数量 31
	maxSequence   = int64(-1 ^ (-1 << sequenceBits))   // 支持的最大序列号数量 4095
)

type Generator struct {
	mu         sync.Mutex
	lastTime   int64
	worker     int64
	datacenter int64
	sequence   int64
}

var defaultGenerator *Generator

// Init 初始化全局雪花生成器
// datacenterId: 数据中心 ID（0-31）
// workerId: 机器 ID（0-31）
func Init(datacenterId, workerId int64) error {
	if datacenterId < 0 || datacenterId > maxDatacenter {
		return errors.New("datacenter ID out of range")
	}
	if workerId < 0 || workerId > maxWorker {
		return errors.New("worker ID out of range")
	}
	defaultGenerator = &Generator{
		datacenter: datacenterId,
		worker:     workerId,
		lastTime:   -1,
		sequence:   0,
	}
	return nil
}

// Generate 生成一个新的雪花 ID
func Generate() int64 {
	return defaultGenerator.generate()
}

func (g *Generator) generate() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now().UnixNano() / 1e6 // 毫秒时间戳

	if now == g.lastTime {
		g.sequence = (g.sequence + 1) & maxSequence
		if g.sequence == 0 {
			// 同一毫秒内序列号用完，等待下一毫秒
			for now <= g.lastTime {
				now = time.Now().UnixNano() / 1e6
			}
		}
	} else {
		g.sequence = 0
	}

	g.lastTime = now

	// 拼装 ID：时间戳偏移到最高位 | 数据中心 | 机器ID | 序列号
	id := (now-epoch)<<(datacenterBits+workerBits+sequenceBits) |
		g.datacenter<<(workerBits+sequenceBits) |
		g.worker<<sequenceBits |
		g.sequence

	return id
}
