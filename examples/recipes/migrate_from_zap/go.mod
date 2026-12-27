module example.com/tpt-microlog/zap-recipe

go 1.22

require (
	github.com/tpt-solutions/tpt-microlog/tpt-log-go v0.0.0
	go.uber.org/zap v1.28.0
)

require go.uber.org/multierr v1.10.0 // indirect

replace github.com/tpt-solutions/tpt-microlog/tpt-log-go => ../../../tpt-log-go
