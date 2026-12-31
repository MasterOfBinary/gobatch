package source

import (
	"context"
	"fmt"
)

// defaultChannelBuffer is used when BufferSize is zero, controlling the
// capacity of the output channel created by Channel.Read.
const defaultChannelBuffer = 100

// Channel is a Source that reads from an input channel until it's closed.
// It simplifies using an existing channel as a data source for batch processing.
type Channel[T any] struct {
	// Input is the channel from which this source will read data.
	// The Channel source will not close this channel.
	Input <-chan T
	// BufferSize controls the size of the output buffer (default: 100)
	BufferSize int
}

// Read implements the Source interface by forwarding items from the Input channel
// to the output channel until Input is closed or context is canceled.
//
// Close Input to finish normally and forward every item. Cancellation can
// interrupt a forward after the producer's send has completed. If that item
// cannot be delivered without blocking, it is lost and the error channel
// receives an error wrapping ctx.Err(). Both channels are then closed.
func (s *Channel[T]) Read(ctx context.Context) (<-chan T, <-chan error) {
	bufSize := defaultChannelBuffer
	if s.BufferSize > 0 {
		bufSize = s.BufferSize
	}

	out := make(chan T, bufSize)
	errs := make(chan error, 1) // cancellation must not wait for a receiver

	go func() {
		defer close(out)
		defer close(errs)

		if s.Input == nil {
			// Handle nil input gracefully
			return
		}

		// Check first so a ready input cannot repeatedly win against cancellation.
		for ctx.Err() == nil {
			select {
			case <-ctx.Done():
				return
			case item, ok := <-s.Input:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					// Input cannot be rolled back. Deliver if possible, even
					// when cancellation and a free slot became ready together.
					select {
					case out <- item:
					default:
						errs <- fmt.Errorf("source: dropped pending channel item: %w", ctx.Err())
					}
					return
				case out <- item:
				}
			}
		}
	}()

	return out, errs
}
