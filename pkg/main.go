package main

import (
	"os"

	"github.com/grafana/grafana-plugin-sdk-go/backend/datasource"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/siftingio/siftingio-grafana-datasource/pkg/plugin"
)

func main() {
	// Hand control to the plugin SDK. Manage blocks until Grafana shuts the
	// process down, and along the way it spins up one Datasource instance per
	// configured data source (recreating it whenever the settings change).
	if err := datasource.Manage("siftingio-marketdata-datasource", plugin.NewDatasource, datasource.ManageOpts{}); err != nil {
		log.DefaultLogger.Error(err.Error())
		os.Exit(1)
	}
}
