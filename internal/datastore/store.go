package datastore

import (
	"container/list"
	"sync"
	"time"
)

type Store struct {
	mu sync.RWMutex

	data map[string]Entry

	ttlCount int

	maxKeys  int
	lru      *list.List
	lruIndex map[string]*list.Element
}

func NewStore() *Store {
	return NewStoreWithMaxKeys(0)
}

func NewStoreWithMaxKeys(maxKeys int) *Store {
	s := &Store{
		data:    make(map[string]Entry),
		maxKeys: maxKeys,
	}
	if maxKeys > 0 {
		s.lru = list.New()
		s.lruIndex = make(map[string]*list.Element)
	}
	return s
}

func (s *Store) MaxKeys() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.maxKeys
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

func (s *Store) isExpired(entry Entry) bool {
	return !entry.ExpiresAt.IsZero() && time.Now().After(entry.ExpiresAt)
}

func (s *Store) touchLocked(key string) {
	if s.maxKeys <= 0 {
		return
	}
	if elem, ok := s.lruIndex[key]; ok {
		s.lru.MoveToFront(elem)
		return
	}
	s.lruIndex[key] = s.lru.PushFront(key)
}

func (s *Store) removeLRULocked(key string) {
	if s.maxKeys <= 0 {
		return
	}
	if elem, ok := s.lruIndex[key]; ok {
		s.lru.Remove(elem)
		delete(s.lruIndex, key)
	}
}

func (s *Store) deleteLocked(key string) {
	if entry, ok := s.data[key]; ok {
		if !entry.ExpiresAt.IsZero() && s.ttlCount > 0 {
			s.ttlCount--
		}
		delete(s.data, key)
	}
	s.removeLRULocked(key)
}

func (s *Store) evictIfNeededLocked() {
	if s.maxKeys <= 0 || len(s.data) < s.maxKeys {
		return
	}

	// Only probe for expired keys if at least one key has a TTL, keeping eviction O(1).
	if s.ttlCount > 0 {
		now := time.Now()
		checked := 0
		for key, entry := range s.data {
			if checked >= 8 {
				break
			}
			checked++
			if !entry.ExpiresAt.IsZero() && now.After(entry.ExpiresAt) {
				s.deleteLocked(key)
			}
		}
	}

	for len(s.data) >= s.maxKeys {
		oldest := s.lru.Back()
		if oldest == nil {
			break
		}
		key := oldest.Value.(string)
		s.deleteLocked(key)
	}
}

func (s *Store) Set(key, value string) {

	s.mu.Lock()
	defer s.mu.Unlock()

	if prev, exists := s.data[key]; exists {
		if !prev.ExpiresAt.IsZero() && s.ttlCount > 0 {
			s.ttlCount--
		}
	} else {
		s.evictIfNeededLocked()
	}

	s.data[key] = Entry{
		Value: &Value{
			Type:   StringType,
			String: value,
		},
	}

	s.touchLocked(key)
}

func (s *Store) getEntryForRead(key string) (Entry, bool) {
	if s.maxKeys > 0 {
		s.mu.Lock()
		defer s.mu.Unlock()

		entry, ok := s.data[key]
		if !ok {
			return Entry{}, false
		}
		if s.isExpired(entry) {
			s.deleteLocked(key)
			return Entry{}, false
		}
		s.touchLocked(key)
		return entry, true
	}

	s.mu.RLock()
	entry, ok := s.data[key]
	s.mu.RUnlock()

	if !ok {
		return Entry{}, false
	}
	if s.isExpired(entry) {
		s.Delete(key)
		return Entry{}, false
	}
	return entry, true
}

func (s *Store) Get(key string) (string, bool) {

	entry, ok := s.getEntryForRead(key)
	if !ok {
		return "", false
	}

	if entry.Value.Type != StringType {
		return "", false
	}

	return entry.Value.String, true
}

func (s *Store) Delete(key string) bool {

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[key]; !ok {
		return false
	}

	s.deleteLocked(key)

	return true
}

func (s *Store) Exists(key string) bool {

	s.mu.RLock()
	entry, ok := s.data[key]
	s.mu.RUnlock()

	if !ok {
		return false
	}

	if s.isExpired(entry) {
		s.Delete(key)
		return false
	}

	return true
}

func (s *Store) Expire(key string, seconds int) bool {

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]

	if !ok {
		return false
	}

	hadTTL := !entry.ExpiresAt.IsZero()
	entry.ExpiresAt =
		time.Now().Add(time.Duration(seconds) * time.Second)
	if !hadTTL {
		s.ttlCount++
	}

	s.data[key] = entry

	return true
}

func (s *Store) TTL(key string) int {

	s.mu.RLock()
	entry, ok := s.data[key]
	s.mu.RUnlock()

	if !ok {
		return -2
	}

	if entry.ExpiresAt.IsZero() {
		return -1
	}

	ttl := int(time.Until(entry.ExpiresAt).Seconds())

	if ttl < 0 {

		s.Delete(key)

		return -2
	}

	return ttl
}

func (s *Store) Keys() []string {

	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, len(s.data))

	for key := range s.data {
		keys = append(keys, key)
	}

	return keys
}

func (s *Store) DeleteExpired() {

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ttlCount == 0 {
		return
	}

	now := time.Now()

	for key, entry := range s.data {

		if entry.ExpiresAt.IsZero() {
			continue
		}

		if now.After(entry.ExpiresAt) {
			s.deleteLocked(key)
		}
	}
}

func (s *Store) Export() map[string]Entry {

	s.mu.RLock()
	defer s.mu.RUnlock()

	copyMap := make(map[string]Entry, len(s.data))

	for k, v := range s.data {
		copyMap[k] = v
	}

	return copyMap
}

func (s *Store) Import(data map[string]Entry) {

	s.mu.Lock()
	defer s.mu.Unlock()

	s.data = make(map[string]Entry, len(data))
	s.ttlCount = 0

	if s.maxKeys > 0 {
		s.lru.Init()
		s.lruIndex = make(map[string]*list.Element, len(data))
	}

	for k, v := range data {
		if s.maxKeys > 0 && len(s.data) >= s.maxKeys {
			break
		}
		if !v.ExpiresAt.IsZero() {
			s.ttlCount++
		}
		s.data[k] = v
		s.touchLocked(k)
	}
}

func (s *Store) GetList(key string) (*List, error) {

	entry, ok := s.getEntryForRead(key)
	if !ok {
		return nil, nil
	}

	if entry.Value.Type != ListType {
		return nil, ErrWrongType
	}

	return entry.Value.List, nil
}

func (s *Store) GetOrCreateList(key string) (*List, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]

	if ok && s.isExpired(entry) {
		s.deleteLocked(key)
		ok = false
	}

	if !ok {
		s.evictIfNeededLocked()

		list := NewList()

		s.data[key] = Entry{
			Value: &Value{
				Type: ListType,
				List: list,
			},
		}

		s.touchLocked(key)

		return list, nil
	}

	if entry.Value.Type != ListType {
		return nil, ErrWrongType
	}

	s.touchLocked(key)

	return entry.Value.List, nil
}

func (s *Store) GetHash(key string) (*Hash, error) {

	entry, ok := s.getEntryForRead(key)
	if !ok {
		return nil, nil
	}

	if entry.Value.Type != HashType {
		return nil, ErrWrongType
	}

	return entry.Value.Hash, nil
}

func (s *Store) GetOrCreateHash(key string) (*Hash, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]

	if ok && s.isExpired(entry) {
		s.deleteLocked(key)
		ok = false
	}

	if !ok {
		s.evictIfNeededLocked()

		hash := NewHash()

		s.data[key] = Entry{
			Value: &Value{
				Type: HashType,
				Hash: hash,
			},
		}

		s.touchLocked(key)

		return hash, nil
	}

	if entry.Value.Type != HashType {
		return nil, ErrWrongType
	}

	s.touchLocked(key)

	return entry.Value.Hash, nil
}

func (s *Store) GetSet(key string) (*Set, error) {

	entry, ok := s.getEntryForRead(key)
	if !ok {
		return nil, nil
	}

	if entry.Value.Type != SetType {
		return nil, ErrWrongType
	}

	return entry.Value.Set, nil
}

func (s *Store) GetOrCreateSet(key string) (*Set, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]

	if ok && s.isExpired(entry) {
		s.deleteLocked(key)
		ok = false
	}

	if !ok {
		s.evictIfNeededLocked()

		set := NewSet()

		s.data[key] = Entry{
			Value: &Value{
				Type: SetType,
				Set:  set,
			},
		}

		s.touchLocked(key)

		return set, nil
	}

	if entry.Value.Type != SetType {
		return nil, ErrWrongType
	}

	s.touchLocked(key)

	return entry.Value.Set, nil
}

func (s *Store) GetZSet(key string) (*ZSet, error) {

	entry, ok := s.getEntryForRead(key)
	if !ok {
		return nil, nil
	}

	if entry.Value.Type != ZSetType {
		return nil, ErrWrongType
	}

	return entry.Value.ZSet, nil
}

func (s *Store) GetOrCreateZSet(key string) (*ZSet, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]

	if ok && s.isExpired(entry) {
		s.deleteLocked(key)
		ok = false
	}

	if !ok {
		s.evictIfNeededLocked()

		zset := NewZSet()

		s.data[key] = Entry{
			Value: &Value{
				Type: ZSetType,
				ZSet: zset,
			},
		}

		s.touchLocked(key)

		return zset, nil
	}

	if entry.Value.Type != ZSetType {
		return nil, ErrWrongType
	}

	s.touchLocked(key)

	return entry.Value.ZSet, nil
}
