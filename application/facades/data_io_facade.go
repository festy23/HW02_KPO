package facades

import (
	"context"
	"fmt"
	"strings"

	"hw02_kpo/application/exporters"
	"hw02_kpo/application/importers"
)

type ImporterFactory func(format string) (importers.Importer, error)
type ExporterFactory func(format string) (exporters.Exporter, error)

type DataIOFacade struct {
	importers ImporterFactory
	exporters ExporterFactory
}

func NewDataIOFacade(importers ImporterFactory, exporters ExporterFactory) *DataIOFacade {
	return &DataIOFacade{
		importers: importers,
		exporters: exporters,
	}
}

func (f *DataIOFacade) Import(ctx context.Context, format, path string) error {
	if f.importers == nil {
		return fmt.Errorf("importer factory is not configured")
	}
	importer, err := f.importers(normalizeFormat(format))
	if err != nil {
		return err
	}
	if importer == nil {
		return fmt.Errorf("importer for format %q not found", format)
	}
	return importer.Import(ctx, path)
}

func (f *DataIOFacade) Export(ctx context.Context, format, path string) error {
	if f.exporters == nil {
		return fmt.Errorf("exporter factory is not configured")
	}
	exporter, err := f.exporters(normalizeFormat(format))
	if err != nil {
		return err
	}
	if exporter == nil {
		return fmt.Errorf("exporter for format %q not found", format)
	}
	return exporter.Export(ctx, path)
}

func normalizeFormat(format string) string {
	return strings.ToLower(strings.TrimSpace(format))
}
