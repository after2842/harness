package shell

const maxOutputBytes = 64 * 1024

type outputBuffer struct {
    data      []byte
    truncated bool
}

func newOutputBuffer() outputBuffer {
    return outputBuffer{
        data: make([]byte, 0, maxOutputBytes),
    }
}

func (b *outputBuffer) append(p []byte) {

    // new output p is larger than limit
    if len(p) >= maxOutputBytes {
        if len(p) > maxOutputBytes || len(b.data) > 0 {
            b.truncated = true
        }

        b.data = append(b.data[:0], p[len(p)-maxOutputBytes:]...)
        return
    }

    // sum(new output p, current data) > limit
    overflow := len(b.data) + len(p) - maxOutputBytes

    if overflow > 0 {
		b.data = append(b.data[:0], b.data[overflow:]...)
        b.truncated = true

		return 
    }

	// when enough space, keep both
	b.data = append(b.data, p...)
}


// consume every byte in buffer, and return it as string
func (b *outputBuffer) drain() (string, bool) {
    content := string(b.data)
    truncated := b.truncated

    b.data = b.data[:0]
    b.truncated = false

    return content, truncated
}