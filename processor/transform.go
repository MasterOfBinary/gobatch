package processor

import (
	"context"
	"fmt"

	"github.com/MasterOfBinary/gobatch/batch"
)

// TransformFunc is a function that transforms an item's Data field.
// It takes the current Data value and returns the new Data value.
type TransformFunc[T any] func(data T) (T, error)

// Transform is a processor that applies a transformation function to each item's Data field.
// It can be used to convert, modify, or restructure data during batch processing.
type Transform[T any] struct {
	// Func is the transformation function to apply to each item's Data field.
	// If nil, items pass through unchanged.
	Func TransformFunc[T]

	// StopOnError determines whether to stop processing items after a transformation error.
	// If true, the first transformation failure is returned both as a
	// processor error and on the item. Remaining items in this batch are
	// marked as skipped unless they already carry an error. Later stages
	// still run and should skip items with errors.
	// If false, items with transformation errors will have their Error field set but processing continues.
	// Default is false (continue processing).
	StopOnError bool
}

// Process implements the Processor interface by applying the transformation function
// to each item's Data field.
func (p *Transform[T]) Process(_ context.Context, items []*batch.Item[T]) ([]*batch.Item[T], error) {
	if len(items) == 0 || p.Func == nil {
		return items, nil
	}

	for i, item := range items {
		if item.Error != nil {
			// Skip items that already have errors
			continue
		}

		newData, err := p.Func(item.Data)
		if err != nil {
			item.Error = err

			if p.StopOnError {
				// Downstream stages must not mistake the raw tail for output.
				for _, skipped := range items[i+1:] {
					if skipped.Error == nil {
						skipped.Error = fmt.Errorf("transform: skipped item %d after failure on item %d", skipped.ID, item.ID)
					}
				}
				return items, err
			}
		} else {
			item.Data = newData
		}
	}

	return items, nil
}
