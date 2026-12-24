package redis

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	Client *redis.Client
}

// ZMember 有序集合成员及其分数
type ZMember struct {
	Score  float64
	Member string
}

// ignoreNil 将 redis.Nil（key/field 不存在）转为 nil error
func ignoreNil(err error) error {
	if errors.Is(err, redis.Nil) {
		return nil
	}
	return err
}

func (r *RedisClient) InitClient(
	addr string,
) error {
	r.Client = redis.NewClient(
		&redis.Options{
			Addr: addr,
		},
	)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := r.Client.Ping(ctx).Result()
	if err != nil {
		return err
	}
	return nil
}

func (r *RedisClient) CloseClient() error {
	return r.Client.Close()
}

// ---------- Key ----------

// Del 删除一个或多个 key
// @param timeout 操作超时时间
// @param keys key 列表
// @return int64 实际删除的数量
// @return error 错误信息
func (r *RedisClient) Del(timeout time.Duration, keys ...string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.Del(ctx, keys...).Result()
}

// Exists 判断 key 是否存在
// @param timeout 操作超时时间
// @param keys key 列表
// @return int64 存在的 key 数量
// @return error 错误信息
func (r *RedisClient) Exists(timeout time.Duration, keys ...string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.Exists(ctx, keys...).Result()
}

// Expire 设置 key 过期时间
// @param timeout 操作超时时间
// @param key key
// @param expiration key 过期时间
// @return bool 是否设置成功（key 存在时为 true）
// @return error 错误信息
func (r *RedisClient) Expire(timeout time.Duration, key string, expiration time.Duration) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.Expire(ctx, key, expiration).Result()
}

// TTL 获取 key 剩余生存时间
// @param timeout 操作超时时间
// @param key key
// @return time.Duration 剩余时间；key 不存在为 -2；未设置过期为 -1
// @return error 错误信息
func (r *RedisClient) TTL(timeout time.Duration, key string) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.TTL(ctx, key).Result()
}

// ---------- String ----------

// Set 设置字符串值，不过期
// @param timeout 操作超时时间
// @param key key
// @param value 值
// @return error 错误信息
func (r *RedisClient) Set(timeout time.Duration, key string, value string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.Set(ctx, key, value, 0).Err()
}

// Get 获取字符串值；key 不存在时返回空字符串且 error 为 nil
// @param timeout 操作超时时间
// @param key key
// @return string 值
// @return error 错误信息
func (r *RedisClient) Get(timeout time.Duration, key string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	val, err := r.Client.Get(ctx, key).Result()
	return val, ignoreNil(err)
}

// SetNX 仅当 key 不存在时设置；不过期
// @param timeout 操作超时时间
// @param key key
// @param value 值
// @return bool 是否设置成功
// @return error 错误信息
func (r *RedisClient) SetNX(timeout time.Duration, key string, value string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.SetNX(ctx, key, value, 0).Result()
}

// SetEx 设置字符串值并指定过期时间
// @param timeout 操作超时时间
// @param key key
// @param value 值
// @param expiration key 过期时间
// @return error 错误信息
func (r *RedisClient) SetEx(timeout time.Duration, key string, value string, expiration time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.SetEx(ctx, key, value, expiration).Err()
}

// Incr 将 key 中储存的数字值增一
// @param timeout 操作超时时间
// @param key key
// @return int64 增加后的值
// @return error 错误信息
func (r *RedisClient) Incr(timeout time.Duration, key string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.Incr(ctx, key).Result()
}

// Decr 将 key 中储存的数字值减一
// @param timeout 操作超时时间
// @param key key
// @return int64 减少后的值
// @return error 错误信息
func (r *RedisClient) Decr(timeout time.Duration, key string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.Decr(ctx, key).Result()
}

// MGet 批量获取字符串值；不存在的 key 对应空字符串
// @param timeout 操作超时时间
// @param keys key 列表
// @return []string 值列表（与 keys 顺序对应）
// @return error 错误信息
func (r *RedisClient) MGet(timeout time.Duration, keys ...string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	vals, err := r.Client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	result := make([]string, len(vals))
	for i, v := range vals {
		if v == nil {
			result[i] = ""
			continue
		}
		s, ok := v.(string)
		if !ok {
			result[i] = ""
			continue
		}
		result[i] = s
	}
	return result, nil
}

// MSet 批量设置字符串值
// @param timeout 操作超时时间
// @param values key-value 成对传入，如 key1, val1, key2, val2
// @return error 错误信息
func (r *RedisClient) MSet(timeout time.Duration, values ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args := make([]interface{}, len(values))
	for i, v := range values {
		args[i] = v
	}
	return r.Client.MSet(ctx, args...).Err()
}

// ---------- List ----------

// LPush 将一个或多个值插入到列表头部
// @param timeout 操作超时时间
// @param key key
// @param values 值列表
// @return int64 操作后列表长度
// @return error 错误信息
func (r *RedisClient) LPush(timeout time.Duration, key string, values ...string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args := make([]interface{}, len(values))
	for i, v := range values {
		args[i] = v
	}
	return r.Client.LPush(ctx, key, args...).Result()
}

// RPush 将一个或多个值插入到列表尾部
// @param timeout 操作超时时间
// @param key key
// @param values 值列表
// @return int64 操作后列表长度
// @return error 错误信息
func (r *RedisClient) RPush(timeout time.Duration, key string, values ...string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args := make([]interface{}, len(values))
	for i, v := range values {
		args[i] = v
	}
	return r.Client.RPush(ctx, key, args...).Result()
}

// LPop 移除并返回列表头部元素；列表为空或不存在时返回空字符串且 error 为 nil
// @param timeout 操作超时时间
// @param key key
// @return string 值
// @return error 错误信息
func (r *RedisClient) LPop(timeout time.Duration, key string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	val, err := r.Client.LPop(ctx, key).Result()
	return val, ignoreNil(err)
}

// RPop 移除并返回列表尾部元素；列表为空或不存在时返回空字符串且 error 为 nil
// @param timeout 操作超时时间
// @param key key
// @return string 值
// @return error 错误信息
func (r *RedisClient) RPop(timeout time.Duration, key string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	val, err := r.Client.RPop(ctx, key).Result()
	return val, ignoreNil(err)
}

// LRange 获取列表指定区间内的元素
// @param timeout 操作超时时间
// @param key key
// @param start 起始下标
// @param stop 结束下标
// @return []string 元素列表
// @return error 错误信息
func (r *RedisClient) LRange(timeout time.Duration, key string, start, stop int64) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.LRange(ctx, key, start, stop).Result()
}

// LLen 获取列表长度
// @param timeout 操作超时时间
// @param key key
// @return int64 长度
// @return error 错误信息
func (r *RedisClient) LLen(timeout time.Duration, key string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.LLen(ctx, key).Result()
}

// LIndex 通过下标获取列表元素；下标越界或不存在时返回空字符串且 error 为 nil
// @param timeout 操作超时时间
// @param key key
// @param index 下标
// @return string 值
// @return error 错误信息
func (r *RedisClient) LIndex(timeout time.Duration, key string, index int64) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	val, err := r.Client.LIndex(ctx, key, index).Result()
	return val, ignoreNil(err)
}

// LTrim 对列表进行修剪，只保留指定区间内的元素
// @param timeout 操作超时时间
// @param key key
// @param start 起始下标
// @param stop 结束下标
// @return error 错误信息
func (r *RedisClient) LTrim(timeout time.Duration, key string, start, stop int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.LTrim(ctx, key, start, stop).Err()
}

// ---------- Set ----------

// SAdd 向集合添加一个或多个成员
// @param timeout 操作超时时间
// @param key key
// @param members 成员列表
// @return int64 成功添加的新成员数量
// @return error 错误信息
func (r *RedisClient) SAdd(timeout time.Duration, key string, members ...string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args := make([]interface{}, len(members))
	for i, m := range members {
		args[i] = m
	}
	return r.Client.SAdd(ctx, key, args...).Result()
}

// SRem 移除集合中一个或多个成员
// @param timeout 操作超时时间
// @param key key
// @param members 成员列表
// @return int64 成功移除的成员数量
// @return error 错误信息
func (r *RedisClient) SRem(timeout time.Duration, key string, members ...string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args := make([]interface{}, len(members))
	for i, m := range members {
		args[i] = m
	}
	return r.Client.SRem(ctx, key, args...).Result()
}

// SMembers 返回集合中的所有成员
// @param timeout 操作超时时间
// @param key key
// @return []string 成员列表
// @return error 错误信息
func (r *RedisClient) SMembers(timeout time.Duration, key string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.SMembers(ctx, key).Result()
}

// SIsMember 判断 member 是否是集合的成员
// @param timeout 操作超时时间
// @param key key
// @param member 成员
// @return bool 是否是成员
// @return error 错误信息
func (r *RedisClient) SIsMember(timeout time.Duration, key string, member string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.SIsMember(ctx, key, member).Result()
}

// SCard 获取集合的成员数量
// @param timeout 操作超时时间
// @param key key
// @return int64 成员数量
// @return error 错误信息
func (r *RedisClient) SCard(timeout time.Duration, key string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.SCard(ctx, key).Result()
}

// SPop 随机移除并返回集合中的一个成员；集合为空或不存在时返回空字符串且 error 为 nil
// @param timeout 操作超时时间
// @param key key
// @return string 成员
// @return error 错误信息
func (r *RedisClient) SPop(timeout time.Duration, key string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	val, err := r.Client.SPop(ctx, key).Result()
	return val, ignoreNil(err)
}

// ---------- Hash ----------

// HSet 设置哈希表 field 的值；可一次设置多个 field-value
// @param timeout 操作超时时间
// @param key key
// @param values field-value 成对传入，如 field1, val1, field2, val2
// @return int64 新增 field 的数量
// @return error 错误信息
func (r *RedisClient) HSet(timeout time.Duration, key string, values ...string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args := make([]interface{}, len(values))
	for i, v := range values {
		args[i] = v
	}
	return r.Client.HSet(ctx, key, args...).Result()
}

// HGet 获取哈希表中指定 field 的值；field 不存在时返回空字符串且 error 为 nil
// @param timeout 操作超时时间
// @param key key
// @param field 字段
// @return string 值
// @return error 错误信息
func (r *RedisClient) HGet(timeout time.Duration, key string, field string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	val, err := r.Client.HGet(ctx, key, field).Result()
	return val, ignoreNil(err)
}

// HGetAll 获取哈希表中所有的字段和值
// @param timeout 操作超时时间
// @param key key
// @return map[string]string 字段到值的映射
// @return error 错误信息
func (r *RedisClient) HGetAll(timeout time.Duration, key string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.HGetAll(ctx, key).Result()
}

// HDel 删除哈希表中一个或多个字段
// @param timeout 操作超时时间
// @param key key
// @param fields 字段列表
// @return int64 成功删除的字段数量
// @return error 错误信息
func (r *RedisClient) HDel(timeout time.Duration, key string, fields ...string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.HDel(ctx, key, fields...).Result()
}

// HExists 判断哈希表中是否存在指定字段
// @param timeout 操作超时时间
// @param key key
// @param field 字段
// @return bool 是否存在
// @return error 错误信息
func (r *RedisClient) HExists(timeout time.Duration, key string, field string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.HExists(ctx, key, field).Result()
}

// HKeys 获取哈希表中的所有字段名
// @param timeout 操作超时时间
// @param key key
// @return []string 字段名列表
// @return error 错误信息
func (r *RedisClient) HKeys(timeout time.Duration, key string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.HKeys(ctx, key).Result()
}

// HLen 获取哈希表中字段的数量
// @param timeout 操作超时时间
// @param key key
// @return int64 字段数量
// @return error 错误信息
func (r *RedisClient) HLen(timeout time.Duration, key string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.HLen(ctx, key).Result()
}

// HIncrBy 为哈希表中的字段值加上指定增量
// @param timeout 操作超时时间
// @param key key
// @param field 字段
// @param incr 增量
// @return int64 增加后的值
// @return error 错误信息
func (r *RedisClient) HIncrBy(timeout time.Duration, key string, field string, incr int64) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.HIncrBy(ctx, key, field, incr).Result()
}

// ---------- ZSet ----------

// ZAdd 向有序集合添加一个或多个成员
// @param timeout 操作超时时间
// @param key key
// @param members 成员及分数
// @return int64 成功添加的新成员数量
// @return error 错误信息
func (r *RedisClient) ZAdd(timeout time.Duration, key string, members ...ZMember) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	zs := make([]redis.Z, len(members))
	for i, m := range members {
		zs[i] = redis.Z{Score: m.Score, Member: m.Member}
	}
	return r.Client.ZAdd(ctx, key, zs...).Result()
}

// ZRem 移除有序集合中一个或多个成员
// @param timeout 操作超时时间
// @param key key
// @param members 成员列表
// @return int64 成功移除的成员数量
// @return error 错误信息
func (r *RedisClient) ZRem(timeout time.Duration, key string, members ...string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args := make([]interface{}, len(members))
	for i, m := range members {
		args[i] = m
	}
	return r.Client.ZRem(ctx, key, args...).Result()
}

// ZRange 通过索引区间返回有序集合中的成员（按分数从小到大）
// @param timeout 操作超时时间
// @param key key
// @param start 起始下标
// @param stop 结束下标
// @return []string 成员列表
// @return error 错误信息
func (r *RedisClient) ZRange(timeout time.Duration, key string, start, stop int64) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.ZRange(ctx, key, start, stop).Result()
}

// ZRangeWithScores 通过索引区间返回有序集合中的成员及分数
// @param timeout 操作超时时间
// @param key key
// @param start 起始下标
// @param stop 结束下标
// @return []ZMember 成员及分数列表
// @return error 错误信息
func (r *RedisClient) ZRangeWithScores(timeout time.Duration, key string, start, stop int64) ([]ZMember, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	zs, err := r.Client.ZRangeWithScores(ctx, key, start, stop).Result()
	if err != nil {
		return nil, err
	}
	result := make([]ZMember, len(zs))
	for i, z := range zs {
		member, _ := z.Member.(string)
		result[i] = ZMember{Score: z.Score, Member: member}
	}
	return result, nil
}

// ZScore 返回有序集合成员的分数
// @param timeout 操作超时时间
// @param key key
// @param member 成员
// @return float64 分数
// @return bool 成员是否存在
// @return error 错误信息
func (r *RedisClient) ZScore(timeout time.Duration, key string, member string) (float64, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	val, err := r.Client.ZScore(ctx, key, member).Result()
	if err == redis.Nil {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return val, true, nil
}

// ZCard 获取有序集合的成员数量
// @param timeout 操作超时时间
// @param key key
// @return int64 成员数量
// @return error 错误信息
func (r *RedisClient) ZCard(timeout time.Duration, key string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.ZCard(ctx, key).Result()
}

// ZRank 返回有序集合成员的排名（按分数从小到大，从 0 开始）
// @param timeout 操作超时时间
// @param key key
// @param member 成员
// @return int64 排名
// @return bool 成员是否存在
// @return error 错误信息
func (r *RedisClient) ZRank(timeout time.Duration, key string, member string) (int64, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	val, err := r.Client.ZRank(ctx, key, member).Result()
	if err == redis.Nil {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return val, true, nil
}

// ZIncrBy 为有序集合成员的分数加上增量
// @param timeout 操作超时时间
// @param key key
// @param increment 增量
// @param member 成员
// @return float64 增加后的分数
// @return error 错误信息
func (r *RedisClient) ZIncrBy(timeout time.Duration, key string, increment float64, member string) (float64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Client.ZIncrBy(ctx, key, increment, member).Result()
}
