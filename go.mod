module openappsec.io/smartsync-shared-files

go 1.26.0

require (
	github.com/go-chi/chi v4.1.2+incompatible
	github.com/google/wire v0.7.0
	openappsec.io/configuration v0.5.5
	openappsec.io/ctxutils v0.5.0
	openappsec.io/errors v0.7.0
	openappsec.io/health v0.2.1
	openappsec.io/httputils v0.11.1
	openappsec.io/log v0.9.0
	openappsec.io/tracer v0.5.0
)

require (
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-viper/mapstructure/v2 v2.6.0 // indirect
	github.com/opentracing/opentracing-go v1.2.0 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/sagikazarmark/locafero v0.12.0 // indirect
	github.com/sirupsen/logrus v1.10.2 // indirect
	github.com/spf13/afero v1.16.1 // indirect
	github.com/spf13/cast v1.11.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/spf13/viper v1.21.0 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	github.com/uber/jaeger-client-go v2.30.0+incompatible // indirect
	github.com/uber/jaeger-lib v2.4.1+incompatible // indirect
	go.uber.org/atomic v1.12.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
)

replace (
	openappsec.io/configuration => ./dependencies/openappsec.io/configuration
	openappsec.io/ctxutils => ./dependencies/openappsec.io/ctxutils
	openappsec.io/errors => ./dependencies/openappsec.io/errors
	openappsec.io/health => ./dependencies/openappsec.io/health
	openappsec.io/httputils => ./dependencies/openappsec.io/httputils
	openappsec.io/kafka => ./dependencies/openappsec.io/kafka
	openappsec.io/log => ./dependencies/openappsec.io/log
	openappsec.io/redis => ./dependencies/openappsec.io/redis
	openappsec.io/tracer => ./dependencies/openappsec.io/tracer
)
