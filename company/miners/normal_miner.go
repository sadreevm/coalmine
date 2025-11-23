package miners

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

const (
	TypeMinerNormal   MinerType = "normal"
	NormalMinerSalary           = 50
)

type NormalMiner struct {
	id       uuid.UUID
	energy   *atomic.Int64
	power    *atomic.Int64
	interval time.Duration
}

func NewNormalMiner() *NormalMiner {
	const (
		normalMinerEnergy   = 45
		normalMinerPower    = 3
		normalMinerInterval = 2 * time.Second
	)

	energy := &atomic.Int64{}
	power := &atomic.Int64{}

	energy.Add(normalMinerEnergy)
	power.Add(normalMinerPower)

	return &NormalMiner{
		id:       uuid.New(),
		energy:   energy,
		power:    power,
		interval: normalMinerInterval,
	}
}

func (n *NormalMiner) Run(ctx context.Context) <-chan Coal {
	transferPoint := make(chan Coal)

	go func() {
		defer func() {
			close(transferPoint)
			fmt.Println("normal miner stopped", n.id)
		}()

		fmt.Println("normal miner started", n.id)

		select {
		case <-ctx.Done():
			return
		case <-time.After(n.interval):
		}

		select {
		case <-ctx.Done():
			return
		case transferPoint <- Coal(n.power.Load()):
			if new := n.energy.Add(-1); new <= 0 {
				return
			}
		}

	}()

	return transferPoint
}

func (n *NormalMiner) Info() MinerInfo {
	return MinerInfo{
		ID:          n.id,
		MinerType:   TypeMinerNormal,
		MinerPower:  n.power.Load(),
		MinerEnergy: n.energy.Load(),
	}
}
