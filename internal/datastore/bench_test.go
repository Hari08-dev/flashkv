package datastore

import (
	"fmt"
	"testing"
)

func BenchmarkStoreSet(b *testing.B) {
	s := NewStore()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Set(fmt.Sprintf("key:%d", i%10000), "value")
	}
}

func BenchmarkStoreGet(b *testing.B) {
	s := NewStore()
	for i := 0; i < 10000; i++ {
		s.Set(fmt.Sprintf("key:%d", i), "value")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Get(fmt.Sprintf("key:%d", i%10000))
	}
}

func BenchmarkStoreSetLRU(b *testing.B) {
	s := NewStoreWithMaxKeys(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Set(fmt.Sprintf("key:%d", i), "value")
	}
}

func BenchmarkStoreParallelGet(b *testing.B) {
	s := NewStore()
	for i := 0; i < 1000; i++ {
		s.Set(fmt.Sprintf("key:%d", i), "value")
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			s.Get(fmt.Sprintf("key:%d", i%1000))
			i++
		}
	})
}

func BenchmarkListPushPop(b *testing.B) {
	s := NewStore()
	list, _ := s.GetOrCreateList("bench:list")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		list.RPush("item")
		list.LPop()
	}
}

func BenchmarkHashSetGet(b *testing.B) {
	s := NewStore()
	hash, _ := s.GetOrCreateHash("bench:hash")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		field := fmt.Sprintf("f:%d", i%1000)
		hash.Set(field, "v")
		hash.Get(field)
	}
}

func BenchmarkSetAddContains(b *testing.B) {
	s := NewStore()
	set, _ := s.GetOrCreateSet("bench:set")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		member := fmt.Sprintf("m:%d", i%1000)
		set.Add(member)
		set.Contains(member)
	}
}

func BenchmarkZSetAddRange(b *testing.B) {
	s := NewStore()
	zset, _ := s.GetOrCreateZSet("bench:zset")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		zset.Add(fmt.Sprintf("m:%d", i%1000), float64(i%500))
		if i%10 == 0 {
			zset.Range(0, 9)
		}
	}
}
