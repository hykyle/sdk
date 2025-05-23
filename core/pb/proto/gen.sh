# go get github.com/gogo/protobuf/protoc-gen-gofast

protoc -I . --gofast_out=../ *.proto
