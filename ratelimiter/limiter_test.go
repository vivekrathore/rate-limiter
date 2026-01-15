package ratelimiter

import (
	"fmt"
	"math"
	"sync"
	"testing"
	"time"
)






func TestAllow_1 ( t * testing.T) {

	fmt.Println("running 1st test")


	config := Config{
		Rate: 10,
		Capacity: 20,
		InitialTokens: 20,
		TTL: 5 * time.Minute,
	}

	limiter := New(config)
	defer limiter.Stop()


	//Allow 20 burst request
	for i := 0; i < 20; i++ {
		result := limiter.Allow("user1")
		if !result.Allowed {
			t.Errorf("Request %d should be allowed, but was denied", i)
		}
		expected := float64(20 - i - 1)
		if math.Abs(result.Remaining-expected) > 0.001 {
			t.Errorf("Expected remaining %.2f, got %.2f", expected, result.Remaining)
		}
	}

	//after this it should deny
	result := limiter.Allow("user1")

	if result.Allowed {
		t.Errorf("Request should be denied when capacity exceeded")
	}
	expected := 0.00
	if math.Abs(result.Remaining-expected) > 0.001 {
		t.Errorf("Expected remaining %.2f, got %.2f", expected, result.Remaining)
	}

	// Test: Should allow after token refill
	time.Sleep(110 * time.Millisecond) // Wait for 1 token (10 tokens/sec = 100ms per token)
	result = limiter.Allow("user1")
	if !result.Allowed {
		t.Error("Request should be allowed after token refill")
	}

}


func TestAllow_2 ( t * testing.T) {

	config := Config{
		Rate: 100,
		Capacity: 100,
		InitialTokens: 0,
		TTL: 5 * time.Minute,
	}


	limiter := New(config)
	defer limiter.Stop()

	//initial tokens are zero so it shouldn't allow initially
	result := limiter.Allow("user1")

	if result.Allowed {
		t.Errorf("request should have been denied if initial tokens are zero")
	}

	if result.Remaining >1 {
		t.Errorf("remaining token should be 0, but got %d", int(result.Remaining))
	}


	//wait for 10 milliseconds
	time.Sleep(10 * time.Millisecond)

	if result.Remaining ==float64(1){
		t.Errorf("remaining token should be 1, but got %d", int(result.Remaining))
	}

	result = limiter.Allow("user1")
	if !result.Allowed {
		t.Errorf("request should have been allowed ")
	}

}



func TestAllow_3 ( t * testing.T) {

	config := Config{
		Rate: 100,
		Capacity: 100,
		InitialTokens: 10,
		TTL: 5 * time.Minute,
	}


	limiter := New(config)
	defer limiter.Stop()

	
	//Allow 10 burst request for user1
	for i := 0; i < 10; i++ {
		result := limiter.Allow("user1")
		if !result.Allowed {
			t.Errorf("Request %d should be allowed, but was denied", i)
		}
		expected := float64(10 - i - 1)
		if math.Abs(result.Remaining-expected) > 0.01 {
			t.Errorf("Expected remaining %.2f, got %.2f", expected, result.Remaining)
		}
	}

	// now for user1 the request should be denied but for user2 it should be allowed

	result := limiter.Allow("user1")

	if result.Allowed {
		t.Errorf("Request should be denied when capacity exceeded")
	}
	expected := 0.00
	if math.Abs(result.Remaining-expected) > 0.01 {
		t.Errorf("Expected remaining %.2f, got %.2f", expected, result.Remaining)
	}

	//for new user it should allow
	result = limiter.Allow("user2")

	if !result.Allowed {
		t.Errorf("Request should be allowed for new user")
	}
	expected = 9.00
	if math.Abs(result.Remaining-expected) > 0.001 {
		t.Errorf("Expected remaining %.2f, got %.2f", expected, result.Remaining)
	}


}


func TestAllow_4 ( t * testing.T) {

	config := Config{
		Rate: 100,
		Capacity: 100,
		InitialTokens: 100,
		TTL: 5 * time.Minute,
	}


	limiter := New(config)
	defer limiter.Stop()


	var allowedCount int
	var deniedCount int

	var wg sync.WaitGroup

	var mu sync.Mutex



	for i := 0; i< 200; i++ {

		wg.Add(1)

		go func () { 

			defer wg.Done()

			result := limiter.Allow("user1")
			mu.Lock()

			if result.Allowed{
				allowedCount++
			}else {
				deniedCount++
			}
			mu.Unlock()

		}()
	}

	wg.Wait()

	if allowedCount != 100{
		t.Errorf("expected allowed count is %d, but got %d", int(config.InitialTokens), allowedCount )
	}

	if deniedCount != 100{
		t.Errorf("expected denied count is %d, but got %d", 100, deniedCount )
	}

}


func TestAllow_5 (t * testing.T) {
	config := Config{
		Rate: 0,
		Capacity: 100,
		InitialTokens: 10,
		TTL: 5 * time.Minute,
	}


	limiter := New(config)
	defer limiter.Stop()

	//Allow burst request for initial tokens count only
	for i := 0; i < int(config.InitialTokens); i++ {
		result := limiter.Allow("user1")
		if !result.Allowed {
			t.Errorf("Request %d should be allowed, but was denied", i)
		}
		expected := float64(int(config.InitialTokens) - i - 1)
		if math.Abs(result.Remaining-expected) > 0.001 {
			t.Errorf("Expected remaining %.2f, got %.2f", expected, result.Remaining)
		}
	}

	time.Sleep(1 * time.Second)
	result := limiter.Allow("user1")
	if result.Allowed {
		t.Errorf("Request should not be allowed as the rate is 0")
	}
}


//high rate
func TestAllow_6 ( t* testing.T) {


	config := Config{
		Rate: 1000000,
		Capacity: 10000,
		InitialTokens: 100,
		TTL: 5 * time.Minute,
	}


	limiter := New(config)
	defer limiter.Stop()


	beforeTime := time.Now()


	currTokens := config.InitialTokens

	//consume initial tokens 
	for i := 0; i < int(config.InitialTokens); i++ {
		result := limiter.Allow("user1")
		if !result.Allowed {
			t.Errorf("Request %d should be allowed, but was denied", i)
		}
		// expected := float64(int(config.InitialTokens) - i - 1)
		// if math.Abs(result.Remaining-expected) > 0.001 {
		// 	t.Errorf("Expected remaining %.2f, got %.2f", expected, result.Remaining)
		// }
		currTokens= result.Remaining
	}

	timeDiff := time.Now().Sub(beforeTime).Seconds()
	extraTokensAdded := timeDiff * config.Rate

	// At very high rates (1M tokens/sec), timing precision becomes an issue
	// Each Allow() call has overhead, and tokens are added discretely, not continuously
	// Allow for up to 5% difference or 5 tokens, whichever is larger
	expectedDifference := math.Max(5.0, extraTokensAdded * 0.05)
	actualDifference := math.Abs(extraTokensAdded - currTokens)
	
	if actualDifference > expectedDifference {
		t.Errorf("Token refill precision issue: expected difference <= %.3f, got %.3f (extraTokensAdded: %.3f, currTokens: %.3f)", 
			expectedDifference, actualDifference, extraTokensAdded, currTokens)
	}
	
	// Also verify that tokens were actually added (not zero)
	if currTokens < 10 {
		t.Errorf("Expected significant token refill at high rate, but got only %.3f tokens", currTokens)
	}

}




