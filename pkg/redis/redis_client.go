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

func (r *RedisClient) InitClient(ctx context.Context, addr string) error {
	r.Client = redis.NewClient(
		&redis.Options{
			Addr: addr,
		},
	)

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
// @param ctx 请求上下文（超时/取消由上层控制）
// @param keys key 列表
// @return int64 实际删除的数量
// @return error 错误信息
func (r *RedisClient) Del(ctx context.Context, keys ...string) (int64, error) {
	return r.Client.Del(ctx, keys...).Result()
}

// Exists 判断 key 是否存在
// @param ctx 请求上下文（超时/取消由上层控制）
// @param keys key 列表
// @return int64 存在的 key 数量
// @return error 错误信息
func (r *RedisClient) Exists(ctx context.Context, keys ...string) (int64, error) {
	return r.Client.Exists(ctx, keys...).Result()
}

// Expire 设置 key 过期时间
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param expiration key 过期时间
// @return bool 是否设置成功（key 存在时为 true）
// @return error 错误信息
func (r *RedisClient) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	return r.Client.Expire(ctx, key, expiration).Result()
}

// TTL 获取 key 剩余生存时间
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return time.Duration 剩余时间；key 不存在为 -2；未设置过期为 -1
// @return error 错误信息
func (r *RedisClient) TTL(ctx context.Context, key string) (time.Duration, error) {
	return r.Client.TTL(ctx, key).Result()
}

// ---------- String ----------

// Set 设置字符串值；expiration 为 0 表示不过期
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param value 值
// @param expiration key 过期时间，0 表示不过期
// @return error 错误信息
func (r *RedisClient) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	return r.Client.Set(ctx, key, value, expiration).Err()
}

// Get 获取字符串值；key 不存在时返回空字符串且 error 为 nil
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return string 值
// @return error 错误信息
func (r *RedisClient) Get(ctx context.Context, key string) (string, error) {
	val, err := r.Client.Get(ctx, key).Result()
	return val, ignoreNil(err)
}

// SetNX 仅当 key 不存在时设置；不过期
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param value 值
// @return bool 是否设置成功
// @return error 错误信息
func (r *RedisClient) SetNX(ctx context.Context, key string, value string) (bool, error) {
	return r.Client.SetNX(ctx, key, value, 0).Result()
}


// Incr 将 key 中储存的数字值增一
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return int64 增加后的值
// @return error 错误信息
func (r *RedisClient) Incr(ctx context.Context, key string) (int64, error) {
	return r.Client.Incr(ctx, key).Result()
}

// Decr 将 key 中储存的数字值减一
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return int64 减少后的值
// @return error 错误信息
func (r *RedisClient) Decr(ctx context.Context, key string) (int64, error) {
	return r.Client.Decr(ctx, key).Result()
}

// MGet 批量获取字符串值；不存在的 key 对应空字符串
// @param ctx 请求上下文（超时/取消由上层控制）
// @param keys key 列表
// @return []string 值列表（与 keys 顺序对应）
// @return error 错误信息
func (r *RedisClient) MGet(ctx context.Context, keys ...string) ([]string, error) {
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
// @param ctx 请求上下文（超时/取消由上层控制）
// @param values key-value 成对传入，如 key1, val1, key2, val2
// @return error 错误信息
func (r *RedisClient) MSet(ctx context.Context, values ...string) error {
	args := make([]interface{}, len(values))
	for i, v := range values {
		args[i] = v
	}
	return r.Client.MSet(ctx, args...).Err()
}

// ---------- List ----------

// LPush 将一个或多个值插入到列表头部
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param values 值列表
// @return int64 操作后列表长度
// @return error 错误信息
func (r *RedisClient) LPush(ctx context.Context, key string, values ...string) (int64, error) {
	args := make([]interface{}, len(values))
	for i, v := range values {
		args[i] = v
	}
	return r.Client.LPush(ctx, key, args...).Result()
}

// RPush 将一个或多个值插入到列表尾部
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param values 值列表
// @return int64 操作后列表长度
// @return error 错误信息
func (r *RedisClient) RPush(ctx context.Context, key string, values ...string) (int64, error) {
	args := make([]interface{}, len(values))
	for i, v := range values {
		args[i] = v
	}
	return r.Client.RPush(ctx, key, args...).Result()
}

// LPop 移除并返回列表头部元素；列表为空或不存在时返回空字符串且 error 为 nil
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return string 值
// @return error 错误信息
func (r *RedisClient) LPop(ctx context.Context, key string) (string, error) {
	val, err := r.Client.LPop(ctx, key).Result()
	return val, ignoreNil(err)
}

// RPop 移除并返回列表尾部元素；列表为空或不存在时返回空字符串且 error 为 nil
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return string 值
// @return error 错误信息
func (r *RedisClient) RPop(ctx context.Context, key string) (string, error) {
	val, err := r.Client.RPop(ctx, key).Result()
	return val, ignoreNil(err)
}

// LRange 获取列表指定区间内的元素
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param start 起始下标
// @param stop 结束下标
// @return []string 元素列表
// @return error 错误信息
func (r *RedisClient) LRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return r.Client.LRange(ctx, key, start, stop).Result()
}

// LLen 获取列表长度
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return int64 长度
// @return error 错误信息
func (r *RedisClient) LLen(ctx context.Context, key string) (int64, error) {
	return r.Client.LLen(ctx, key).Result()
}

// LIndex 通过下标获取列表元素；下标越界或不存在时返回空字符串且 error 为 nil
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param index 下标
// @return string 值
// @return error 错误信息
func (r *RedisClient) LIndex(ctx context.Context, key string, index int64) (string, error) {
	val, err := r.Client.LIndex(ctx, key, index).Result()
	return val, ignoreNil(err)
}

// LTrim 对列表进行修剪，只保留指定区间内的元素
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param start 起始下标
// @param stop 结束下标
// @return error 错误信息
func (r *RedisClient) LTrim(ctx context.Context, key string, start, stop int64) error {
	return r.Client.LTrim(ctx, key, start, stop).Err()
}

// ---------- Set ----------

// SAdd 向集合添加一个或多个成员
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param members 成员列表
// @return int64 成功添加的新成员数量
// @return error 错误信息
func (r *RedisClient) SAdd(ctx context.Context, key string, members ...string) (int64, error) {
	args := make([]interface{}, len(members))
	for i, m := range members {
		args[i] = m
	}
	return r.Client.SAdd(ctx, key, args...).Result()
}

// SRem 移除集合中一个或多个成员
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param members 成员列表
// @return int64 成功移除的成员数量
// @return error 错误信息
func (r *RedisClient) SRem(ctx context.Context, key string, members ...string) (int64, error) {
	args := make([]interface{}, len(members))
	for i, m := range members {
		args[i] = m
	}
	return r.Client.SRem(ctx, key, args...).Result()
}

// SMembers 返回集合中的所有成员
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return []string 成员列表
// @return error 错误信息
func (r *RedisClient) SMembers(ctx context.Context, key string) ([]string, error) {
	return r.Client.SMembers(ctx, key).Result()
}

// SIsMember 判断 member 是否是集合的成员
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param member 成员
// @return bool 是否是成员
// @return error 错误信息
func (r *RedisClient) SIsMember(ctx context.Context, key string, member string) (bool, error) {
	return r.Client.SIsMember(ctx, key, member).Result()
}

// SCard 获取集合的成员数量
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return int64 成员数量
// @return error 错误信息
func (r *RedisClient) SCard(ctx context.Context, key string) (int64, error) {
	return r.Client.SCard(ctx, key).Result()
}

// SPop 随机移除并返回集合中的一个成员；集合为空或不存在时返回空字符串且 error 为 nil
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return string 成员
// @return error 错误信息
func (r *RedisClient) SPop(ctx context.Context, key string) (string, error) {
	val, err := r.Client.SPop(ctx, key).Result()
	return val, ignoreNil(err)
}

// ---------- Hash ----------

// HSet 设置哈希表 field 的值；可一次设置多个 field-value
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param values field-value 成对传入，如 field1, val1, field2, val2
// @return int64 新增 field 的数量
// @return error 错误信息
func (r *RedisClient) HSet(ctx context.Context, key string, values ...string) (int64, error) {
	args := make([]interface{}, len(values))
	for i, v := range values {
		args[i] = v
	}
	return r.Client.HSet(ctx, key, args...).Result()
}

// HGet 获取哈希表中指定 field 的值；field 不存在时返回空字符串且 error 为 nil
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param field 字段
// @return string 值
// @return error 错误信息
func (r *RedisClient) HGet(ctx context.Context, key string, field string) (string, error) {
	val, err := r.Client.HGet(ctx, key, field).Result()
	return val, ignoreNil(err)
}

// HGetAll 获取哈希表中所有的字段和值
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return map[string]string 字段到值的映射
// @return error 错误信息
func (r *RedisClient) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return r.Client.HGetAll(ctx, key).Result()
}

// HDel 删除哈希表中一个或多个字段
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param fields 字段列表
// @return int64 成功删除的字段数量
// @return error 错误信息
func (r *RedisClient) HDel(ctx context.Context, key string, fields ...string) (int64, error) {
	return r.Client.HDel(ctx, key, fields...).Result()
}

// HExists 判断哈希表中是否存在指定字段
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param field 字段
// @return bool 是否存在
// @return error 错误信息
func (r *RedisClient) HExists(ctx context.Context, key string, field string) (bool, error) {
	return r.Client.HExists(ctx, key, field).Result()
}

// HKeys 获取哈希表中的所有字段名
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return []string 字段名列表
// @return error 错误信息
func (r *RedisClient) HKeys(ctx context.Context, key string) ([]string, error) {
	return r.Client.HKeys(ctx, key).Result()
}

// HLen 获取哈希表中字段的数量
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return int64 字段数量
// @return error 错误信息
func (r *RedisClient) HLen(ctx context.Context, key string) (int64, error) {
	return r.Client.HLen(ctx, key).Result()
}

// HIncrBy 为哈希表中的字段值加上指定增量
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param field 字段
// @param incr 增量
// @return int64 增加后的值
// @return error 错误信息
func (r *RedisClient) HIncrBy(ctx context.Context, key string, field string, incr int64) (int64, error) {
	return r.Client.HIncrBy(ctx, key, field, incr).Result()
}

// ---------- ZSet ----------

// ZAdd 向有序集合添加一个或多个成员
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param members 成员及分数
// @return int64 成功添加的新成员数量
// @return error 错误信息
func (r *RedisClient) ZAdd(ctx context.Context, key string, members ...ZMember) (int64, error) {
	zs := make([]redis.Z, len(members))
	for i, m := range members {
		zs[i] = redis.Z{Score: m.Score, Member: m.Member}
	}
	return r.Client.ZAdd(ctx, key, zs...).Result()
}

// ZRem 移除有序集合中一个或多个成员
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param members 成员列表
// @return int64 成功移除的成员数量
// @return error 错误信息
func (r *RedisClient) ZRem(ctx context.Context, key string, members ...string) (int64, error) {
	args := make([]interface{}, len(members))
	for i, m := range members {
		args[i] = m
	}
	return r.Client.ZRem(ctx, key, args...).Result()
}

// ZRange 通过索引区间返回有序集合中的成员（按分数从小到大）
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param start 起始下标
// @param stop 结束下标
// @return []string 成员列表
// @return error 错误信息
func (r *RedisClient) ZRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return r.Client.ZRange(ctx, key, start, stop).Result()
}

// ZRangeWithScores 通过索引区间返回有序集合中的成员及分数
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param start 起始下标
// @param stop 结束下标
// @return []ZMember 成员及分数列表
// @return error 错误信息
func (r *RedisClient) ZRangeWithScores(ctx context.Context, key string, start, stop int64) ([]ZMember, error) {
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
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param member 成员
// @return float64 分数
// @return bool 成员是否存在
// @return error 错误信息
func (r *RedisClient) ZScore(ctx context.Context, key string, member string) (float64, bool, error) {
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
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @return int64 成员数量
// @return error 错误信息
func (r *RedisClient) ZCard(ctx context.Context, key string) (int64, error) {
	return r.Client.ZCard(ctx, key).Result()
}

// ZRank 返回有序集合成员的排名（按分数从小到大，从 0 开始）
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param member 成员
// @return int64 排名
// @return bool 成员是否存在
// @return error 错误信息
func (r *RedisClient) ZRank(ctx context.Context, key string, member string) (int64, bool, error) {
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
// @param ctx 请求上下文（超时/取消由上层控制）
// @param key key
// @param increment 增量
// @param member 成员
// @return float64 增加后的分数
// @return error 错误信息
func (r *RedisClient) ZIncrBy(ctx context.Context, key string, increment float64, member string) (float64, error) {
	return r.Client.ZIncrBy(ctx, key, increment, member).Result()
}
