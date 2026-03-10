package sstable

import (
	"bigTable/bloomfilter"
	"bigTable/filesystem"
	"bigTable/types"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
)

const SSTableMagic = uint32(0xB16B00B5)

type SSTableBlock struct {
	cells []*types.Cell
}

type SSTableIndex struct {
	BlockOffsets []int64
	FirstKeys    []types.CellKey
}

type SSTableFooter struct {
	IndexOffset int64
	BloomOffset int64
	Magic       uint32
}

type SSTableWriter struct {
	path         string
	fs           *filesystem.FileSystem
	buf          bytes.Buffer
	index        SSTableIndex
	bloom        *bloomfilter.BloomFilter
	blockCells   []*types.Cell
	blockSize    int
	maxBlockSize int
}

func NewSSTableWriter(fs *filesystem.FileSystem, path string) *SSTableWriter {
	return &SSTableWriter{path: path, fs: fs, bloom: bloomfilter.NewBloomFilter(10000, 0.01), maxBlockSize: 64 * 1024}
}

func (w *SSTableWriter) flushBlock() {
	if len(w.blockCells) == 0 {
		return
	}
	offset := int64(w.buf.Len())
	w.index.BlockOffsets = append(w.index.BlockOffsets, offset)
	w.index.FirstKeys = append(w.index.FirstKeys, w.blockCells[0].Key())
	enc := json.NewEncoder(&w.buf)
	binary.Write(&w.buf, binary.LittleEndian, uint32(len(w.blockCells)))
	for _, c := range w.blockCells {
		enc.Encode(c)
	}
	w.blockCells = nil
	w.blockSize = 0
}

func (w *SSTableWriter) Add(cell *types.Cell) {
	w.blockCells = append(w.blockCells, cell)
	w.blockSize += len(cell.Row) + len(cell.Col.Family) + len(cell.Col.Qualifier) + len(cell.Value) + 16
	bloomKey := fmt.Sprintf("%s\x00%s\x00%s", cell.Row, cell.Col.Family, cell.Col.Qualifier)
	w.bloom.Add([]byte(bloomKey))
	if w.blockSize > w.maxBlockSize {
		w.flushBlock()
	}
}

func (w *SSTableWriter) Finish() error {
	w.flushBlock()
	indexOffset := int64(w.buf.Len())
	indexEnc := json.NewEncoder(&w.buf)
	indexEnc.Encode(&w.index)

	bloomOffset := int64(w.buf.Len())
	bloomEnc := json.NewEncoder(&w.buf)
	bloomEnc.Encode(w.bloom)

	footer := SSTableFooter{
		IndexOffset: indexOffset,
		BloomOffset: bloomOffset,
		Magic:       SSTableMagic,
	}
	binary.Write(&w.buf, binary.LittleEndian, footer.IndexOffset)
	binary.Write(&w.buf, binary.LittleEndian, footer.BloomOffset)
	binary.Write(&w.buf, binary.LittleEndian, footer.Magic)
	return w.fs.Write(w.path, w.buf.Bytes())
}
