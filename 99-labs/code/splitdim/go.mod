module splitdim

go 1.27.1

require (
	github.com/stretchr/testify v1.12.1
	kvstore v0.0.0-00010101000000-000000000000
	resilient v0.0.0-00010101000000-000000000000
)

require go.yaml.in/yaml/v3 v3.0.5 // indirect

replace kvstore => ../kvstore

replace transactionlog => ../transactionlog

replace resilient => ../resilient
