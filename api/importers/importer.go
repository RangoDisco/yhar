package importers

import (
	"context"
)

type Importer interface {
	Import(ctx context.Context) error
}
