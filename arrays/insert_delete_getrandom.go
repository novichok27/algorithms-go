package arrays

import "math/rand/v2"

type RandomizedSet struct {
	vals []int
	idx  map[int]int
}

func Constructor() RandomizedSet {
	return RandomizedSet{
		idx: make(map[int]int),
	}
}

func (this *RandomizedSet) Insert(val int) bool {
	if _, ok := this.idx[val]; ok {
		return false
	}
	this.vals = append(this.vals, val)
	this.idx[val] = len(this.vals) - 1
	return true
}

func (this *RandomizedSet) Remove(val int) bool {
	if _, ok := this.idx[val]; !ok {
		return false
	}
	n := len(this.vals) - 1
	idx := this.idx[val]

	this.idx[val], this.idx[this.vals[n]] = this.idx[this.vals[n]], this.idx[val]
	this.vals[idx], this.vals[n] = this.vals[n], this.vals[idx]
	this.vals = this.vals[:n]
	delete(this.idx, val)
	return true
}

func (this *RandomizedSet) GetRandom() int {
	return this.vals[rand.IntN(len(this.vals))]
}
