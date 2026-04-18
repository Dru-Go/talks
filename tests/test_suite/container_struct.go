// Container wraps testcontainers with database and cache connections
type Container struct {
	PostgresContainer *postgres.PostgresContainer
	RedisContainer    *redisContainer.RedisContainer
	DB                *gorm.DB
	Redis             *redis.Client
}

// Terminate gracefully shuts down all containers
func (c *Container) Terminate() error {...}

// CleanupDatabase cleans all test data from database tables
func (c *Container) CleanupDatabase(t *testing.T) {...}
func (c *Container) CleanupCache(t *testing.T) {...}
func (c *Container) SetupTestMain(t *testing.T) {...}
func (c *Container) RunStandardMigrations(t *testing.T) {...}