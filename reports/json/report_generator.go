package json

import (
	_ "embed"
	"encoding/json"
	"github.com/Iilun/static-openapivalidator/logger"
	"github.com/Iilun/static-openapivalidator/reports"
	"os"
)

func NewReporter(filePath string) Reporter {
	return Reporter{filePath: filePath}
}

type Reporter struct {
	filePath string
}

func (r Reporter) Generate(report reports.Report) error {
	logger.Log("Reporting: generating JSON report")
	bytes, err := json.Marshal(report)
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, bytes, 0644)
}
