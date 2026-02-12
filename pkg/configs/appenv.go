package configs

type AppEnv string

const (
	Development AppEnv = "dev"
	Production  AppEnv = "prod"
	Testing     AppEnv = "test"
)

func (ev AppEnv) String() string {
	switch ev {
	case Development:
		return "development"
	case Production:
		return "production"
	case Testing:
		return "testing"
	default:
		return "unknown"
	}
}

var validAppEnvs = []AppEnv{
	Development,
	Production,
	Testing,
}

func NormalizeAppEnv(env string) AppEnv {
	switch env {
	case "dev", "development":
		return Development
	case "prod", "production":
		return Production
	case "test", "testing":
		return Testing
	default:
		return ""
	}
}
