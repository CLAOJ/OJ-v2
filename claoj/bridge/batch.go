package bridge

import (
	"fmt"
	"time"

	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/redis/go-redis/v9"
)

// The judge brackets a subtask's tests with batch-begin and batch-end but does
// not number them on the tests themselves. v1 kept the count on its judge
// connection; packets here are separate requests, so it lives in Redis.
const batchStateTTL = 24 * time.Hour

func batchStateKey(subID uint) string { return fmt.Sprintf("grading:batch:%d", subID) }

type batchState struct {
	Number int  `redis:"number"`
	Open   bool `redis:"open"`
}

func loadBatch(subID uint) (batchState, error) {
	var st batchState
	err := cache.Client.HGetAll(cache.Ctx, batchStateKey(subID)).Scan(&st)
	return st, err
}

func saveBatch(subID uint, st batchState) error {
	_, err := cache.Client.TxPipelined(cache.Ctx, func(p redis.Pipeliner) error {
		p.HSet(cache.Ctx, batchStateKey(subID), st)
		p.Expire(cache.Ctx, batchStateKey(subID), batchStateTTL)
		return nil
	})
	return err
}

func resetBatch(subID uint) error {
	return cache.Client.Del(cache.Ctx, batchStateKey(subID)).Err()
}

// currentBatch is the subtask the next tests belong to, nil outside one.
func currentBatch(subID uint) (*int, error) {
	st, err := loadBatch(subID)
	if err != nil || !st.Open {
		return nil, err
	}
	return &st.Number, nil
}

func onBatchBegin(subID uint) error {
	if err := db.DB.Model(&models.Submission{}).Where("id = ?", subID).Update("batch", true).Error; err != nil {
		return err
	}
	return openBatch(subID)
}

// openBatch begins the next subtask. An open one stays: the packet was sent again,
// since subtasks never nest.
func openBatch(subID uint) error {
	st, err := loadBatch(subID)
	if err != nil || st.Open {
		return err
	}
	return saveBatch(subID, batchState{Number: st.Number + 1, Open: true})
}

func onBatchEnd(subID uint) error {
	st, err := loadBatch(subID)
	if err != nil {
		return err
	}
	return saveBatch(subID, batchState{Number: st.Number})
}
