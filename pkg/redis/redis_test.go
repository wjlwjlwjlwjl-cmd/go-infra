package redis

import (
	"testing"
	"time"
)

const testTimeout = 3 * time.Second

func TestRedisClient(t *testing.T) {
	client := &RedisClient{}
	err := client.InitClient("127.0.0.1:6379")
	if err != nil {
		t.Fatalf("InitClient failed: %v", err)
	}
	t.Logf("InitClient success")
	defer client.CloseClient()

	t.Run("Key", testKey(client))
	t.Run("String", testString(client))
	t.Run("List", testList(client))
	t.Run("Set", testSet(client))
	t.Run("Hash", testHash(client))
	t.Run("ZSet", testZSet(client))
}

func testKey(client *RedisClient) func(t *testing.T) {
	return func(t *testing.T) {
		key := "go-infra:test:key"
		defer client.Del(testTimeout, key)

		err := client.Set(testTimeout, key, "v")
		if err != nil {
			t.Fatalf("Set failed: %v", err)
		}

		n, err := client.Exists(testTimeout, key)
		if err != nil {
			t.Fatalf("Exists failed: %v", err)
		}
		if n != 1 {
			t.Fatalf("Exists want 1, got %d", n)
		}
		t.Logf("Exists success: %d", n)

		ok, err := client.Expire(testTimeout, key, 10*time.Second)
		if err != nil {
			t.Fatalf("Expire failed: %v", err)
		}
		if !ok {
			t.Fatalf("Expire want true")
		}
		t.Logf("Expire success")

		ttl, err := client.TTL(testTimeout, key)
		if err != nil {
			t.Fatalf("TTL failed: %v", err)
		}
		if ttl <= 0 || ttl > 10*time.Second {
			t.Fatalf("TTL unexpected: %v", ttl)
		}
		t.Logf("TTL success: %v", ttl)

		deleted, err := client.Del(testTimeout, key)
		if err != nil {
			t.Fatalf("Del failed: %v", err)
		}
		if deleted != 1 {
			t.Fatalf("Del want 1, got %d", deleted)
		}
		t.Logf("Del success: %d", deleted)
	}
}

func testString(client *RedisClient) func(t *testing.T) {
	return func(t *testing.T) {
		key := "go-infra:test:string"
		keyNX := "go-infra:test:string:nx"
		keyEx := "go-infra:test:string:ex"
		keyIncr := "go-infra:test:string:incr"
		keyM1 := "go-infra:test:string:m1"
		keyM2 := "go-infra:test:string:m2"
		defer client.Del(testTimeout, key, keyNX, keyEx, keyIncr, keyM1, keyM2)

		err := client.Set(testTimeout, key, "hello")
		if err != nil {
			t.Fatalf("Set failed: %v", err)
		}
		t.Logf("Set success")

		val, err := client.Get(testTimeout, key)
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		if val != "hello" {
			t.Fatalf("Get want hello, got %s", val)
		}
		t.Logf("Get success: %s", val)

		missing, err := client.Get(testTimeout, "go-infra:test:string:missing")
		if err != nil {
			t.Fatalf("Get missing failed: %v", err)
		}
		if missing != "" {
			t.Fatalf("Get missing want empty, got %s", missing)
		}
		t.Logf("Get missing success")

		ok, err := client.SetNX(testTimeout, keyNX, "nx")
		if err != nil {
			t.Fatalf("SetNX failed: %v", err)
		}
		if !ok {
			t.Fatalf("SetNX first want true")
		}
		ok, err = client.SetNX(testTimeout, keyNX, "nx2")
		if err != nil {
			t.Fatalf("SetNX second failed: %v", err)
		}
		if ok {
			t.Fatalf("SetNX second want false")
		}
		t.Logf("SetNX success")

		err = client.SetEx(testTimeout, keyEx, "ex", 10*time.Second)
		if err != nil {
			t.Fatalf("SetEx failed: %v", err)
		}
		t.Logf("SetEx success")

		n, err := client.Incr(testTimeout, keyIncr)
		if err != nil {
			t.Fatalf("Incr failed: %v", err)
		}
		if n != 1 {
			t.Fatalf("Incr want 1, got %d", n)
		}
		n, err = client.Decr(testTimeout, keyIncr)
		if err != nil {
			t.Fatalf("Decr failed: %v", err)
		}
		if n != 0 {
			t.Fatalf("Decr want 0, got %d", n)
		}
		t.Logf("Incr/Decr success")

		err = client.MSet(testTimeout, keyM1, "a", keyM2, "b")
		if err != nil {
			t.Fatalf("MSet failed: %v", err)
		}
		vals, err := client.MGet(testTimeout, keyM1, keyM2, "go-infra:test:string:m-missing")
		if err != nil {
			t.Fatalf("MGet failed: %v", err)
		}
		if len(vals) != 3 || vals[0] != "a" || vals[1] != "b" || vals[2] != "" {
			t.Fatalf("MGet unexpected: %v", vals)
		}
		t.Logf("MSet/MGet success: %v", vals)
	}
}

func testList(client *RedisClient) func(t *testing.T) {
	return func(t *testing.T) {
		key := "go-infra:test:list"
		defer client.Del(testTimeout, key)

		n, err := client.RPush(testTimeout, key, "a", "b")
		if err != nil {
			t.Fatalf("RPush failed: %v", err)
		}
		if n != 2 {
			t.Fatalf("RPush want 2, got %d", n)
		}
		t.Logf("RPush success: %d", n)

		n, err = client.LPush(testTimeout, key, "z")
		if err != nil {
			t.Fatalf("LPush failed: %v", err)
		}
		if n != 3 {
			t.Fatalf("LPush want 3, got %d", n)
		}
		t.Logf("LPush success: %d", n)

		length, err := client.LLen(testTimeout, key)
		if err != nil {
			t.Fatalf("LLen failed: %v", err)
		}
		if length != 3 {
			t.Fatalf("LLen want 3, got %d", length)
		}
		t.Logf("LLen success: %d", length)

		idx, err := client.LIndex(testTimeout, key, 0)
		if err != nil {
			t.Fatalf("LIndex failed: %v", err)
		}
		if idx != "z" {
			t.Fatalf("LIndex want z, got %s", idx)
		}
		t.Logf("LIndex success: %s", idx)

		rangeVals, err := client.LRange(testTimeout, key, 0, -1)
		if err != nil {
			t.Fatalf("LRange failed: %v", err)
		}
		if len(rangeVals) != 3 || rangeVals[0] != "z" || rangeVals[1] != "a" || rangeVals[2] != "b" {
			t.Fatalf("LRange unexpected: %v", rangeVals)
		}
		t.Logf("LRange success: %v", rangeVals)

		err = client.LTrim(testTimeout, key, 1, -1)
		if err != nil {
			t.Fatalf("LTrim failed: %v", err)
		}
		t.Logf("LTrim success")

		left, err := client.LPop(testTimeout, key)
		if err != nil {
			t.Fatalf("LPop failed: %v", err)
		}
		if left != "a" {
			t.Fatalf("LPop want a, got %s", left)
		}
		t.Logf("LPop success: %s", left)

		right, err := client.RPop(testTimeout, key)
		if err != nil {
			t.Fatalf("RPop failed: %v", err)
		}
		if right != "b" {
			t.Fatalf("RPop want b, got %s", right)
		}
		t.Logf("RPop success: %s", right)

		empty, err := client.LPop(testTimeout, key)
		if err != nil {
			t.Fatalf("LPop empty failed: %v", err)
		}
		if empty != "" {
			t.Fatalf("LPop empty want empty, got %s", empty)
		}
		t.Logf("LPop empty success")
	}
}

func testSet(client *RedisClient) func(t *testing.T) {
	return func(t *testing.T) {
		key := "go-infra:test:set"
		defer client.Del(testTimeout, key)

		n, err := client.SAdd(testTimeout, key, "m1", "m2", "m3")
		if err != nil {
			t.Fatalf("SAdd failed: %v", err)
		}
		if n != 3 {
			t.Fatalf("SAdd want 3, got %d", n)
		}
		t.Logf("SAdd success: %d", n)

		ok, err := client.SIsMember(testTimeout, key, "m1")
		if err != nil {
			t.Fatalf("SIsMember failed: %v", err)
		}
		if !ok {
			t.Fatalf("SIsMember want true")
		}
		t.Logf("SIsMember success")

		card, err := client.SCard(testTimeout, key)
		if err != nil {
			t.Fatalf("SCard failed: %v", err)
		}
		if card != 3 {
			t.Fatalf("SCard want 3, got %d", card)
		}
		t.Logf("SCard success: %d", card)

		members, err := client.SMembers(testTimeout, key)
		if err != nil {
			t.Fatalf("SMembers failed: %v", err)
		}
		if len(members) != 3 {
			t.Fatalf("SMembers want 3, got %v", members)
		}
		t.Logf("SMembers success: %v", members)

		removed, err := client.SRem(testTimeout, key, "m3")
		if err != nil {
			t.Fatalf("SRem failed: %v", err)
		}
		if removed != 1 {
			t.Fatalf("SRem want 1, got %d", removed)
		}
		t.Logf("SRem success: %d", removed)

		popped, err := client.SPop(testTimeout, key)
		if err != nil {
			t.Fatalf("SPop failed: %v", err)
		}
		if popped == "" {
			t.Fatalf("SPop want non-empty")
		}
		t.Logf("SPop success: %s", popped)

		empty, err := client.SPop(testTimeout, "go-infra:test:set:empty")
		if err != nil {
			t.Fatalf("SPop empty failed: %v", err)
		}
		if empty != "" {
			t.Fatalf("SPop empty want empty, got %s", empty)
		}
		t.Logf("SPop empty success")
	}
}

func testHash(client *RedisClient) func(t *testing.T) {
	return func(t *testing.T) {
		key := "go-infra:test:hash"
		defer client.Del(testTimeout, key)

		n, err := client.HSet(testTimeout, key, "f1", "v1", "f2", "v2")
		if err != nil {
			t.Fatalf("HSet failed: %v", err)
		}
		if n != 2 {
			t.Fatalf("HSet want 2, got %d", n)
		}
		t.Logf("HSet success: %d", n)

		val, err := client.HGet(testTimeout, key, "f1")
		if err != nil {
			t.Fatalf("HGet failed: %v", err)
		}
		if val != "v1" {
			t.Fatalf("HGet want v1, got %s", val)
		}
		t.Logf("HGet success: %s", val)

		missing, err := client.HGet(testTimeout, key, "missing")
		if err != nil {
			t.Fatalf("HGet missing failed: %v", err)
		}
		if missing != "" {
			t.Fatalf("HGet missing want empty, got %s", missing)
		}
		t.Logf("HGet missing success")

		all, err := client.HGetAll(testTimeout, key)
		if err != nil {
			t.Fatalf("HGetAll failed: %v", err)
		}
		if all["f1"] != "v1" || all["f2"] != "v2" {
			t.Fatalf("HGetAll unexpected: %v", all)
		}
		t.Logf("HGetAll success: %v", all)

		exists, err := client.HExists(testTimeout, key, "f1")
		if err != nil {
			t.Fatalf("HExists failed: %v", err)
		}
		if !exists {
			t.Fatalf("HExists want true")
		}
		t.Logf("HExists success")

		keys, err := client.HKeys(testTimeout, key)
		if err != nil {
			t.Fatalf("HKeys failed: %v", err)
		}
		if len(keys) != 2 {
			t.Fatalf("HKeys want 2, got %v", keys)
		}
		t.Logf("HKeys success: %v", keys)

		length, err := client.HLen(testTimeout, key)
		if err != nil {
			t.Fatalf("HLen failed: %v", err)
		}
		if length != 2 {
			t.Fatalf("HLen want 2, got %d", length)
		}
		t.Logf("HLen success: %d", length)

		incr, err := client.HIncrBy(testTimeout, key, "cnt", 5)
		if err != nil {
			t.Fatalf("HIncrBy failed: %v", err)
		}
		if incr != 5 {
			t.Fatalf("HIncrBy want 5, got %d", incr)
		}
		t.Logf("HIncrBy success: %d", incr)

		deleted, err := client.HDel(testTimeout, key, "f2")
		if err != nil {
			t.Fatalf("HDel failed: %v", err)
		}
		if deleted != 1 {
			t.Fatalf("HDel want 1, got %d", deleted)
		}
		t.Logf("HDel success: %d", deleted)
	}
}

func testZSet(client *RedisClient) func(t *testing.T) {
	return func(t *testing.T) {
		key := "go-infra:test:zset"
		defer client.Del(testTimeout, key)

		n, err := client.ZAdd(testTimeout, key,
			ZMember{Score: 0, Member: "zero"},
			ZMember{Score: 1, Member: "a"},
			ZMember{Score: 2, Member: "b"},
			ZMember{Score: 3, Member: "c"},
		)
		if err != nil {
			t.Fatalf("ZAdd failed: %v", err)
		}
		if n != 4 {
			t.Fatalf("ZAdd want 4, got %d", n)
		}
		t.Logf("ZAdd success: %d", n)

		score, ok, err := client.ZScore(testTimeout, key, "b")
		if err != nil {
			t.Fatalf("ZScore failed: %v", err)
		}
		if !ok || score != 2 {
			t.Fatalf("ZScore want (2, true), got (%v, %v)", score, ok)
		}
		t.Logf("ZScore success: %v", score)

		zeroScore, ok, err := client.ZScore(testTimeout, key, "zero")
		if err != nil {
			t.Fatalf("ZScore zero failed: %v", err)
		}
		if !ok || zeroScore != 0 {
			t.Fatalf("ZScore zero want (0, true), got (%v, %v)", zeroScore, ok)
		}
		t.Logf("ZScore zero success: %v ok=%v", zeroScore, ok)

		missingScore, ok, err := client.ZScore(testTimeout, key, "missing")
		if err != nil {
			t.Fatalf("ZScore missing failed: %v", err)
		}
		if ok || missingScore != 0 {
			t.Fatalf("ZScore missing want (0, false), got (%v, %v)", missingScore, ok)
		}
		t.Logf("ZScore missing success: ok=%v", ok)

		card, err := client.ZCard(testTimeout, key)
		if err != nil {
			t.Fatalf("ZCard failed: %v", err)
		}
		if card != 4 {
			t.Fatalf("ZCard want 4, got %d", card)
		}
		t.Logf("ZCard success: %d", card)

		rank, ok, err := client.ZRank(testTimeout, key, "zero")
		if err != nil {
			t.Fatalf("ZRank failed: %v", err)
		}
		if !ok || rank != 0 {
			t.Fatalf("ZRank want (0, true), got (%d, %v)", rank, ok)
		}
		t.Logf("ZRank success: %d ok=%v", rank, ok)

		missingRank, ok, err := client.ZRank(testTimeout, key, "missing")
		if err != nil {
			t.Fatalf("ZRank missing failed: %v", err)
		}
		if ok || missingRank != 0 {
			t.Fatalf("ZRank missing want (0, false), got (%d, %v)", missingRank, ok)
		}
		t.Logf("ZRank missing success: ok=%v", ok)

		members, err := client.ZRange(testTimeout, key, 0, -1)
		if err != nil {
			t.Fatalf("ZRange failed: %v", err)
		}
		if len(members) != 4 || members[0] != "zero" || members[1] != "a" || members[2] != "b" || members[3] != "c" {
			t.Fatalf("ZRange unexpected: %v", members)
		}
		t.Logf("ZRange success: %v", members)

		withScores, err := client.ZRangeWithScores(testTimeout, key, 0, -1)
		if err != nil {
			t.Fatalf("ZRangeWithScores failed: %v", err)
		}
		if len(withScores) != 4 || withScores[0].Member != "zero" || withScores[0].Score != 0 ||
			withScores[2].Member != "b" || withScores[2].Score != 2 {
			t.Fatalf("ZRangeWithScores unexpected: %v", withScores)
		}
		t.Logf("ZRangeWithScores success: %+v", withScores)

		newScore, err := client.ZIncrBy(testTimeout, key, 1.5, "a")
		if err != nil {
			t.Fatalf("ZIncrBy failed: %v", err)
		}
		if newScore != 2.5 {
			t.Fatalf("ZIncrBy want 2.5, got %v", newScore)
		}
		t.Logf("ZIncrBy success: %v", newScore)

		removed, err := client.ZRem(testTimeout, key, "c")
		if err != nil {
			t.Fatalf("ZRem failed: %v", err)
		}
		if removed != 1 {
			t.Fatalf("ZRem want 1, got %d", removed)
		}
		t.Logf("ZRem success: %d", removed)
	}
}
