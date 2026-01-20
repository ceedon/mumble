module github.com/ceedon/mumble

go 1.23

require (
	github.com/BurntSushi/toml v1.6.0
	github.com/spf13/cobra v1.10.2
)

require (
	github.com/lithammer/fuzzysearch v1.1.8 // indirect
	golang.org/x/text v0.9.0 // indirect
)

require (
	github.com/ggerganov/whisper.cpp/bindings/go v0.0.0-20260116121605-f53dc74843e9
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
)

replace github.com/ggerganov/whisper.cpp/bindings/go => ./third_party/whisper.cpp/bindings/go
