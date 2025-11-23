package company

import (
	"Coalmine/company/equipment"
	"Coalmine/company/miners"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Company struct {
	incomeCh chan miners.Coal

	mtx    sync.RWMutex
	miners map[miners.MinerType]map[uuid.UUID]miners.Miner

	equipment equipment.Equipment

	companyCtx  context.Context
	companyStop context.CancelFunc

	// -----
	statisctics *CompanyStatistics
}

func NewCompany(ctx context.Context) *Company {
	companyCtx, companyStop := context.WithCancel(ctx)

	c := &Company{
		incomeCh:    make(chan miners.Coal),
		miners:      make(map[miners.MinerType]map[uuid.UUID]miners.Miner),
		equipment:   equipment.NewEquipment(),
		companyCtx:  companyCtx,
		companyStop: companyStop,

		statisctics: NewCompanyStatistics(),
	}

	go c.baseIncome()
	go c.collectIncome()

	return c
}

func (c *Company) collectIncome() {
	for {
		select {
		case <-c.companyCtx.Done():
			return
		case income := <-c.incomeCh:
			c.statisctics.ballance.Add(int64(income))
			fmt.Println("balance:", c.statisctics.ballance.Load())

			c.statisctics.totalEarned.Add(int64(income))
		}
	}
}

func (c *Company) baseIncome() {
	for {
		select {
		case <-c.companyCtx.Done():
			return

		case <-time.After(1 * time.Second):
		}

		select {
		case <-c.companyCtx.Done():
			return
		case c.incomeCh <- 1:
		}
	}
}
