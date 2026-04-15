package data

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
)

type DataOperator interface {
	// GetInputDatas - Query data
	GetInputDatas(lastId any, limit int64) ([]*datamodel.InputData, error)

	// AddOutputData - Write data
	AddOutputData(data map[string]any) error
}

type SourceDataOperator interface {
	// GetInputDatas - Query data
	GetInputDatas(lastId any, limit int64) ([]*datamodel.InputData, error)

	// GetTotalRowCount - Get total row count of source table
	GetTotalRowCount() (int64, error)

	// Cleanup - Release all resources (temporary tables, database connections, etc.)
	Cleanup() error
}

type SinkDataOperator interface {
	// AddOutputData - Write data
	AddOutputData(data map[string]any) error
}