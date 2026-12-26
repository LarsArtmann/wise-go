module github.com/larsartmann/wise-go

// v0.6.0 was tagged on a pre-merge lineage that lacks the v0.5.2/v0.5.3
// fixes (balance listing types param, Corruption classification). Use v0.6.1+.
retract v0.6.0

go 1.27

require (
	github.com/dustin/go-humanize v1.1.0
	github.com/getkin/kin-openapi v0.154.0
	github.com/larsartmann/go-branded-id v0.8.0
	github.com/larsartmann/go-composable-business-types/money v0.6.0
	github.com/larsartmann/go-error-family v0.12.0
	github.com/larsartmann/go-retry v0.9.0
	github.com/onsi/ginkgo/v2 v2.40.1
	github.com/onsi/gomega v1.47.2
	github.com/samber/oops v1.23.2
)

require (
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/bojanz/currency v1.4.4 // indirect
	github.com/cockroachdb/apd/v3 v3.2.3 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-openapi/jsonpointer v1.0.2 // indirect
	github.com/go-task/slim-sprig/v3 v3.0.0 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/pprof v0.0.0-20261213200306-ca7c90aa472b // indirect
	github.com/larsartmann/go-composable-business-types v0.6.0 // indirect
	github.com/larsartmann/go-composable-business-types/locale v0.5.0 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	github.com/samber/lo v1.53.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	go.opentelemetry.io/otel v1.29.0 // indirect
	go.opentelemetry.io/otel/trace v1.29.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	go.yaml.in/yaml/v4 v4.0.0 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)
