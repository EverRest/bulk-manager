package valueobject

// ChunkSize controls single-item vs chunk consume mode.
type ChunkSize int

func (c ChunkSize) IsChunkMode() bool { return c > 1 }

func (c ChunkSize) Int() int { return int(c) }
