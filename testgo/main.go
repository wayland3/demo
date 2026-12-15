package main

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
	"github.com/samber/lo"

	"ttt/domain"
)

const redisAddr = "maque2-dev-redis-master.redis.svc.cluster.local:6379"
const dbNum = 7
const (
	rankDanScoreKey = "rank:dan:score"
	maxDecimal      = 2048
	decimalScale    = 10000

	// DanScoreMultiplier 供调用方计算整数部分；小数位 11bit 即 [0, 1/2048) 由调用方在 score 上自行加上
	DanScoreMultiplier = 1 << 37 // 137438953472
)

type repo struct {
	RDB *redis.Client
}

var r *repo

func init() {
	r = &repo{
		RDB: redis.NewClient(&redis.Options{
			Addr: redisAddr,
			DB:   dbNum,
		}),
	}
}

func main() {
	lo.Ternary(true, "true", "false")

	ctx := context.Background()
	for i := 0; i < 1000; i++ {
		danScore := rand.Int63n(DanScoreMultiplier)
		err := Add(ctx, domain.Rank{
			UserID:   fmt.Sprintf("%d", i),
			Dan:      30,
			DanScore: danScore,
		})
		if err != nil {
			fmt.Printf("Add failed: %+v\n", err)
		}
	}
	removed, err := RemoveTopN(ctx, 700)
	if err != nil {
		fmt.Printf("RemoveTopN failed: %+v\n", err)
		return
	}
	fmt.Printf("done, 1000 records added, top 700 removed: %d\n", removed)
}

// Add 添加
func Add(ctx context.Context, rank domain.Rank) error {
	score := encodeScore(rank.Dan, rank.DanScore, 0)
	return errors.WithStack(r.RDB.ZAdd(ctx, rankDanScoreKey, redis.Z{
		Score:  score,
		Member: rank.UserID,
	}).Err())
}

// RemoveTopN 删除排行榜前 N 名（分数最高的 N 条）
func RemoveTopN(ctx context.Context, n int64) (int64, error) {
	if n <= 0 {
		return 0, nil
	}
	removed, err := r.RDB.ZRemRangeByRank(ctx, rankDanScoreKey, -n, -1).Result()
	return removed, errors.WithStack(err)
}

// 生成排序分数：dan(5bit)*2^37 + dan_score(37bit)。小数 11bit
func encodeScore(dan int64, danScore int64, decimal int64) float64 {
	return float64(dan*DanScoreMultiplier+danScore) + float64(decimal)/decimalScale
}
