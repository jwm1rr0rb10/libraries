package price

import "sync"

type WorkingPairs struct {
	mu   sync.RWMutex
	data []string
}

func NewWorkingPairs(data []string) WorkingPairs {
	return WorkingPairs{data: data}
}

func (c *WorkingPairs) Add(pair string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = append(c.data, pair)
}

func (c *WorkingPairs) Remove(pair string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, v := range c.data {
		if v == pair {
			c.data = append(c.data[:i], c.data[i+1:]...)
			return
		}
	}
}

func (c *WorkingPairs) Pairs() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	value := make([]string, len(c.data))
	copy(value, c.data)

	return value
}

type DataChannel struct {
	set  bool
	data chan Price
}

func NewDataChannel(data chan Price) DataChannel {
	return DataChannel{data: data, set: true}
}

func (c *DataChannel) IsSet() bool {
	if c == nil {
		return false
	}

	return c.set
}

func (c *DataChannel) Data() chan Price {
	if c == nil {
		return nil
	}

	return c.data
}
