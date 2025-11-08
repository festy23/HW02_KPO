package exporters

import "context"

type Exporter interface {
	Export(ctx context.Context, path string) error
}
