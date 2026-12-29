# protoc 29.3 + go install github.com/golang/protobuf/protoc-gen-go@v1.4.2
.PHONY: lq_proto
lq_proto:
	protoc --go_out=plugins=grpc,paths=source_relative:. liqi.proto
	MAJSOUL_GENERATE=1 go test ../../tool -count=1 -run '^TestGenLiqiAPI$$'
