package bloomfilter

import (
	"hash/crc32"
	"math"
)

type BloomFilter struct {
	bits    []uint64
	numBits uint
	numHash uint
}

func NewBloomFilter(expectedItems int, falsePositiveRate float64) *BloomFilter {
	numBits := uint(float64(expectedItems) * (-math.Log(falsePositiveRate)) / (math.Ln2 * math.Ln2))
	numBits = uint(math.Max(float64(numBits), 64))
	numHash := uint(float64(numBits) / float64(expectedItems) * math.Ln2)
	return &BloomFilter{bits: make([]uint64, (numBits+63)/64), numBits: numBits, numHash: numHash}
}

func (bf *BloomFilter) hash(key []byte, seed uint) uint {
	h := crc32.NewIEEE()
	h.Write(key)
	h.Write([]byte{byte(seed)})
	return uint(h.Sum32()) % bf.numBits
}

func (bf *BloomFilter) Add(key []byte) {
	for i := uint(0); i < bf.numHash; i++ {
		pos := bf.hash(key, i)
		bf.bits[pos/64] |= 1 << (pos % 64)
	}
}

func (bf *BloomFilter) MightContain(key []byte) bool {
	for i := uint(0); i < bf.numHash; i++ {
		pos := bf.hash(key, i)
		if bf.bits[pos/64]&(1<<pos%64) == 0 {
			return false
		}
	}
	return true
}
