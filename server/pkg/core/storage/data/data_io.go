package data

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
)

type SourceDataIO struct {
	dataOperator SourceDataOperator
}

func NewSourceDataIO(dataOperator SourceDataOperator) *SourceDataIO {
	return &SourceDataIO{
		dataOperator: dataOperator,
	}
}

func (m *SourceDataIO) GetInputDatas(lastId any, limit int64) ([]*datamodel.InputData, error) {
	return m.dataOperator.GetInputDatas(lastId, limit)
}

func (m *SourceDataIO) GetOperator() SourceDataOperator {
	return m.dataOperator
}

func (m *SourceDataIO) Cleanup() error {
	return m.dataOperator.Cleanup()
}

type SinkDataIO struct {
	dataOperator SinkDataOperator
}

func NewSinkDataIO(dataOperator SinkDataOperator) *SinkDataIO {
	return &SinkDataIO{
		dataOperator: dataOperator,
	}
}

func (m *SinkDataIO) AddOutputData(data map[string]any) error {
	return m.dataOperator.AddOutputData(data)
}
