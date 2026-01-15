package ratelimiter

import (
	"hash/crc32"
	"math"
	"sync"
	"time"
)

type RateLimiter struct {
	rate          float64
	last          time.Time
	currentTokens float64
	capacity      float64
	mu            sync.Mutex
}

type Shard struct {
	mu       sync.Mutex
	limiters map[string]*RateLimiter
	config Config
}

type Manager struct {
	shards []Shard
	config Config
	closech chan struct{}
}

func newManager(numberOfShards int, config Config) *Manager {

	shards := make([]Shard, numberOfShards)
	for i := 0; i < numberOfShards; i++ {
		shards[i] = Shard{
			limiters: make(map[string]*RateLimiter),
			config: config,
		}
	}

	
	manager := &Manager{
		shards: shards,
		config: config,
		closech: make(chan struct{}),

	}

	go manager.startCleanup()

	return manager
}

func (s *Shard) getRateLimiter(userId string) *RateLimiter {
	s.mu.Lock()
	defer s.mu.Unlock()
	rateLimiter, ok := s.limiters[userId]
	if !ok {
		rateLimiter = s.addRateLimiter(userId)
	}
	return rateLimiter
}

func (s *Shard) addRateLimiter( userId string) *RateLimiter {
	s.limiters[userId] = &RateLimiter{
		rate:          s.config.Rate,
		last:          time.Now(),
		currentTokens: s.config.InitialTokens,
		capacity:      s.config.Capacity,
		mu:            sync.Mutex{},
	}
	// fmt.Println(s)
	return s.limiters[userId]
}

func (r *RateLimiter) allow() Result {

	//lock
	r.mu.Lock()
	defer r.mu.Unlock()

	result := Result{}

	//get elapsed time
	currTime := time.Now()

	elapsedTime := currTime.Sub(r.last)

	r.last = currTime
	// fmt.Println("elapsedTime", elapsedTime.Seconds())

	//update the token
	currTokens := math.Min(r.capacity, r.currentTokens+elapsedTime.Seconds()*r.rate)

	if currTokens >= r.capacity {
		result.ResetAt = currTime  // Already at capacity
	} else {
		secondsToReset := (r.capacity - currTokens) / r.rate
		result.ResetAt = currTime.Add(time.Duration(secondsToReset * float64(time.Second)))
	}

	// result.ResetAt= time.Now().Add(time.Duration(float64(time.Second)*(r.capacity-currTokens)/r.rate))
	// fmt.Println("currTokens", r.currentTokens+elapsedTime.Seconds()*r.rate)

	if currTokens >= 1 {
		currTokens -= 1
		r.currentTokens = currTokens
		result.Allowed=true
		result.Remaining= currTokens
		result.RetryAfter=time.Duration(0)

	
		return result
	}
	r.currentTokens = currTokens

	result.Allowed=false
	result.Remaining= currTokens
	result.RetryAfter=time.Duration(float64(time.Second)*(1-currTokens)/r.rate)
	
	return result

}


// startCleanup runs periodic cleanup of inactive rate limiters
func (m *Manager) startCleanup() {
	ticker := time.NewTicker(m.shards[0].config.TTL/5)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			m.cleanup()
		case <-m.closech:
			return
		}
	}
}


func (m *Manager)cleanup (){
	
	for i := range (m.shards){
		m.shards[i].cleanup()
	}

}


func (s *Shard) cleanup () {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for key, limiter := range(s.limiters){
		limiter.mu.Lock()
		lastAccess := limiter.last
		limiter.mu.Unlock()

		if(now.Sub(lastAccess)>s.config.TTL){
			delete(s.limiters, key)
		}
	}

}


func(m *Manager) Stop(){
	close(m.closech)

}



func connectToRateLimiter(config Config) *Manager {
	return newManager(10, config)
}


func(m *Manager) getShard( userId string) *Shard {

	// get the shard for the user
	shardIndex := hash(userId) % len(m.shards)
	// fmt.Println(shardIndex)
	return &m.shards[shardIndex]
}



func hash(userId string) int {
	return int(crc32.ChecksumIEEE([]byte(userId)))
}