package storage

import (
	"bullet-hell/models"
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-redis/redis/v8"
	"sort"
	"time"
)

type RedisStore struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisStore(addr string) (*RedisStore, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	ctx := context.Background()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		return nil, err
	}

	return &RedisStore{
		client: rdb,
		ctx:    ctx,
	}, nil
}

func (s *RedisStore) SaveStats(stats *models.GameStats) error {
	key := fmt.Sprintf("player:%s:stats", stats.PlayerID)
	stats.Timestamp = time.Now().Unix()

	data, err := json.Marshal(stats)
	if err != nil {
		return err
	}

	return s.client.Set(s.ctx, key, data, 0).Err()
}

func (s *RedisStore) GetPlayerStats(playerID string) (*models.GameStats, error) {
	key := fmt.Sprintf("player:%s:stats", playerID)
	data, err := s.client.Get(s.ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var stats models.GameStats
	err = json.Unmarshal([]byte(data), &stats)
	return &stats, err
}

func (s *RedisStore) GetLeaderboard(limit int) ([]*models.GameStats, error) {
	keys, err := s.client.Keys(s.ctx, "player:*:stats").Result()
	if err != nil {
		return nil, err
	}

	var allStats []*models.GameStats
	for _, key := range keys {
		data, err := s.client.Get(s.ctx, key).Result()
		if err != nil {
			continue
		}

		var stats models.GameStats
		if err := json.Unmarshal([]byte(data), &stats); err == nil {
			allStats = append(allStats, &stats)
		}
	}

	sort.Slice(allStats, func(i, j int) bool {
		if allStats[i].Score == allStats[j].Score {
			return allStats[i].MaxCombo > allStats[j].MaxCombo
		}
		return allStats[i].Score > allStats[j].Score
	})

	if limit > 0 && len(allStats) > limit {
		allStats = allStats[:limit]
	}

	return allStats, nil
}

func (s *RedisStore) UpdateHighScore(stats *models.GameStats) error {
	existing, err := s.GetPlayerStats(stats.PlayerID)
	if err == nil && existing != nil {
		if stats.Score < existing.Score {
			stats.Score = existing.Score
		}
		if stats.MaxCombo < existing.MaxCombo {
			stats.MaxCombo = existing.MaxCombo
		}
		if existing.Cleared {
			stats.Cleared = true
		}
	}

	return s.SaveStats(stats)
}

func (s *RedisStore) Close() error {
	return s.client.Close()
}
